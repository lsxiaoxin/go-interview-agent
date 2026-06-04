package knowledge

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

// VectorRetriever retrieves documents by cosine similarity over in-memory embeddings.
type VectorRetriever struct {
	mu       sync.RWMutex
	embedder embedding.Embedder
	entries  []vectorEntry
}

type vectorEntry struct {
	doc    *schema.Document
	vector []float64
}

type vectorScoredDoc struct {
	doc   *schema.Document
	score float64
	index int
}

// NewVectorRetriever embeds docs and creates an in-memory vector retriever.
func NewVectorRetriever(ctx context.Context, docs []*schema.Document, embedder embedding.Embedder) (*VectorRetriever, error) {
	if embedder == nil {
		return nil, fmt.Errorf("embedding model is required")
	}

	r := &VectorRetriever{embedder: embedder}
	entries, err := r.buildEntries(ctx, docs)
	if err != nil {
		return nil, err
	}
	r.entries = entries
	return r, nil
}

// ReplaceDocumentsBySource embeds docs, then atomically replaces old docs from source.
func (r *VectorRetriever) ReplaceDocumentsBySource(ctx context.Context, source string, docs []*schema.Document) error {
	if r == nil {
		return fmt.Errorf("vector retriever is nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	newEntries, err := r.buildEntries(ctx, docs)
	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	kept := make([]vectorEntry, 0, len(r.entries)+len(newEntries))
	for _, entry := range r.entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.doc == nil {
			continue
		}
		if docSource, _ := entry.doc.MetaData["source"].(string); docSource == source {
			continue
		}
		kept = append(kept, entry)
	}

	kept = append(kept, newEntries...)
	r.entries = kept
	return nil
}

// Documents returns a snapshot of indexed documents.
func (r *VectorRetriever) Documents() []*schema.Document {
	r.mu.RLock()
	defer r.mu.RUnlock()

	docs := make([]*schema.Document, 0, len(r.entries))
	for _, entry := range r.entries {
		if entry.doc == nil {
			continue
		}
		docs = append(docs, cloneDocument(entry.doc))
	}
	return docs
}

// Retrieve returns the top documents by cosine similarity to query.
func (r *VectorRetriever) Retrieve(ctx context.Context, query string, opts ...retriever.Option) ([]*schema.Document, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	query = strings.TrimSpace(query)
	if query == "" {
		return []*schema.Document{}, nil
	}

	options := retriever.GetCommonOptions(&retriever.Options{}, opts...)
	topK := defaultTopK
	if options.TopK != nil {
		topK = *options.TopK
	}
	if topK <= 0 {
		return []*schema.Document{}, nil
	}

	queryVectors, err := r.embedder.EmbedStrings(ctx, []string{query})
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}
	if len(queryVectors) != 1 {
		return nil, fmt.Errorf("embed query: expected 1 vector, got %d", len(queryVectors))
	}
	if len(queryVectors[0]) == 0 {
		return nil, fmt.Errorf("embed query: empty vector")
	}

	entries := r.snapshotEntries()
	scored := make([]vectorScoredDoc, 0, len(entries))
	for i, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if entry.doc == nil {
			continue
		}

		score := cosineSimilarity(queryVectors[0], entry.vector)
		if options.ScoreThreshold != nil && score < *options.ScoreThreshold {
			continue
		}

		scored = append(scored, vectorScoredDoc{
			doc:   entry.doc,
			score: score,
			index: i,
		})
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].index < scored[j].index
		}
		return scored[i].score > scored[j].score
	})

	if len(scored) > topK {
		scored = scored[:topK]
	}

	result := make([]*schema.Document, 0, len(scored))
	for _, item := range scored {
		result = append(result, cloneDocument(item.doc).WithScore(item.score))
	}
	return result, nil
}

func (r *VectorRetriever) buildEntries(ctx context.Context, docs []*schema.Document) ([]vectorEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	filtered := make([]*schema.Document, 0, len(docs))
	texts := make([]string, 0, len(docs))
	for _, doc := range docs {
		if doc == nil {
			continue
		}
		content := strings.TrimSpace(doc.Content)
		if content == "" {
			continue
		}
		filtered = append(filtered, doc)
		texts = append(texts, content)
	}
	if len(filtered) == 0 {
		return []vectorEntry{}, nil
	}

	vectors, err := r.embedder.EmbedStrings(ctx, texts)
	if err != nil {
		return nil, fmt.Errorf("embed documents: %w", err)
	}
	if len(vectors) != len(filtered) {
		return nil, fmt.Errorf("embed documents: expected %d vectors, got %d", len(filtered), len(vectors))
	}

	entries := make([]vectorEntry, 0, len(filtered))
	for i, doc := range filtered {
		if len(vectors[i]) == 0 {
			return nil, fmt.Errorf("embed documents: empty vector for doc %s", doc.ID)
		}
		entries = append(entries, vectorEntry{
			doc:    cloneDocument(doc),
			vector: cloneVector(vectors[i]),
		})
	}
	return entries, nil
}

func (r *VectorRetriever) snapshotEntries() []vectorEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entries := make([]vectorEntry, len(r.entries))
	copy(entries, r.entries)
	return entries
}

func cosineSimilarity(a []float64, b []float64) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}

	var dot float64
	var normA float64
	var normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}

	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func cloneVector(vector []float64) []float64 {
	cloned := make([]float64, len(vector))
	copy(cloned, vector)
	return cloned
}

var _ retriever.Retriever = (*VectorRetriever)(nil)
