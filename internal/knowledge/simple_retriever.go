package knowledge

import (
	"context"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

const defaultTopK = 3

// SimpleRetriever retrieves documents by counting keyword hits.
type SimpleRetriever struct {
	mu   sync.RWMutex
	docs []*schema.Document
}

type scoredDoc struct {
	doc   *schema.Document
	score float64
	index int
}

// NewSimpleRetriever creates a keyword-based retriever over in-memory docs.
func NewSimpleRetriever(docs []*schema.Document) *SimpleRetriever {
	return &SimpleRetriever{docs: docs}
}

// AddDocuments appends documents to the in-memory retriever.
func (r *SimpleRetriever) AddDocuments(docs []*schema.Document) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.docs = append(r.docs, docs...)
}

// ReplaceDocumentsBySource removes documents from source and appends the new docs.
func (r *SimpleRetriever) ReplaceDocumentsBySource(ctx context.Context, source string, docs []*schema.Document) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	kept := make([]*schema.Document, 0, len(r.docs)+len(docs))
	for _, doc := range r.docs {
		if err := ctx.Err(); err != nil {
			return err
		}
		if doc == nil {
			continue
		}
		if docSource, _ := doc.MetaData["source"].(string); docSource == source {
			continue
		}
		kept = append(kept, doc)
	}

	kept = append(kept, docs...)
	r.docs = kept
	return nil
}

// Documents returns a snapshot of the current documents.
func (r *SimpleRetriever) Documents() []*schema.Document {
	r.mu.RLock()
	defer r.mu.RUnlock()

	docs := make([]*schema.Document, len(r.docs))
	copy(docs, r.docs)
	return docs
}

// Retrieve returns the top matching documents for query.
func (r *SimpleRetriever) Retrieve(ctx context.Context, query string, opts ...retriever.Option) ([]*schema.Document, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	keywords := tokenize(query)
	if len(keywords) == 0 {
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

	docs := r.Documents()
	scored := make([]scoredDoc, 0, len(docs))
	for i, doc := range docs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if doc == nil {
			continue
		}

		score := scoreDocument(doc, keywords)
		if score <= 0 {
			continue
		}
		if options.ScoreThreshold != nil && score < *options.ScoreThreshold {
			continue
		}

		scored = append(scored, scoredDoc{
			doc:   doc,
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

func scoreDocument(doc *schema.Document, keywords []string) float64 {
	content := strings.ToLower(doc.Content)
	var score float64

	for _, keyword := range keywords {
		if strings.Contains(content, keyword) {
			score++
		}
	}

	return score
}

func tokenize(query string) []string {
	seen := make(map[string]bool)
	tokens := make([]string, 0)

	for _, raw := range strings.FieldsFunc(strings.ToLower(query), isTokenSeparator) {
		token := strings.TrimSpace(raw)
		if token == "" || seen[token] {
			continue
		}
		seen[token] = true
		tokens = append(tokens, token)
	}

	return tokens
}

func isTokenSeparator(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r)
}

func cloneDocument(doc *schema.Document) *schema.Document {
	cloned := &schema.Document{
		ID:      doc.ID,
		Content: doc.Content,
	}

	if doc.MetaData != nil {
		cloned.MetaData = make(map[string]any, len(doc.MetaData))
		for key, value := range doc.MetaData {
			cloned.MetaData[key] = value
		}
	}

	return cloned
}

var _ retriever.Retriever = (*SimpleRetriever)(nil)
