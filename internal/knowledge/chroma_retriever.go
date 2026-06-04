package knowledge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strings"

	chroma "github.com/amikos-tech/chroma-go/pkg/api/v2"
	chromaembedding "github.com/amikos-tech/chroma-go/pkg/embeddings"
	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

const (
	defaultChromaURL        = "http://localhost:8000"
	defaultChromaCollection = "go_interview_agent"
	chromaMetaSource        = "source"
	chromaMetaContentHash   = "content_hash"
)

// ChromaConfig contains connection settings for a Chroma-backed retriever.
type ChromaConfig struct {
	URL        string
	Collection string
}

// ChromaRetriever persists document vectors in Chroma and retrieves by vector search.
type ChromaRetriever struct {
	client     chroma.Client
	collection chroma.Collection
	embedder   embedding.Embedder
}

type chromaEntry struct {
	doc    *schema.Document
	vector []float64
	hash   string
}

// NewChromaRetriever creates a Chroma retriever and indexes the provided documents.
func NewChromaRetriever(ctx context.Context, docs []*schema.Document, embedder embedding.Embedder, cfg ChromaConfig) (*ChromaRetriever, error) {
	if embedder == nil {
		return nil, fmt.Errorf("embedding model is required")
	}

	url := firstNonEmpty(strings.TrimSpace(cfg.URL), defaultChromaURL)
	collectionName := firstNonEmpty(strings.TrimSpace(cfg.Collection), defaultChromaCollection)

	client, err := chroma.NewHTTPClient(chroma.WithBaseURL(url))
	if err != nil {
		return nil, fmt.Errorf("create Chroma HTTP client: %w", err)
	}

	collection, err := client.GetOrCreateCollection(ctx, collectionName,
		chroma.WithEmbeddingFunctionCreate(chromaembedding.NewConsistentHashEmbeddingFunction()),
	)
	if err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("get or create Chroma collection %q: %w", collectionName, err)
	}

	r := &ChromaRetriever{
		client:     client,
		collection: collection,
		embedder:   embedder,
	}
	if err := r.IndexDocuments(ctx, docs); err != nil {
		_ = client.Close()
		return nil, err
	}

	return r, nil
}

// IndexDocuments groups documents by source and syncs changed chunks into Chroma.
func (r *ChromaRetriever) IndexDocuments(ctx context.Context, docs []*schema.Document) error {
	if r == nil {
		return fmt.Errorf("chroma retriever is nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	bySource := make(map[string][]*schema.Document)
	for _, doc := range docs {
		if doc == nil {
			continue
		}
		source := documentSource(doc)
		if source == "" {
			source = "unknown"
		}
		bySource[source] = append(bySource[source], doc)
	}

	for source, sourceDocs := range bySource {
		if err := r.ReplaceDocumentsBySource(ctx, source, sourceDocs); err != nil {
			return err
		}
	}
	return nil
}

// ReplaceDocumentsBySource syncs one source: upserts changed chunks and removes stale chunk IDs.
func (r *ChromaRetriever) ReplaceDocumentsBySource(ctx context.Context, source string, docs []*schema.Document) error {
	if r == nil {
		return fmt.Errorf("chroma retriever is nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	source = strings.TrimSpace(source)
	if source == "" {
		return fmt.Errorf("source is required")
	}

	existing, err := r.existingHashesBySource(ctx, source)
	if err != nil {
		return err
	}
	if len(docs) == 0 {
		return r.deleteIDs(ctx, mapKeys(existing))
	}

	changedDocs := make([]*schema.Document, 0, len(docs))
	newIDs := make(map[string]bool, len(docs))
	for _, doc := range docs {
		if doc == nil || strings.TrimSpace(doc.Content) == "" {
			continue
		}
		docID := strings.TrimSpace(doc.ID)
		if docID == "" {
			return fmt.Errorf("document id is required for source %q", source)
		}

		hash := contentHash(doc.Content)
		newIDs[docID] = true
		if existing[docID] == hash {
			continue
		}
		changedDocs = append(changedDocs, withDocumentSource(doc, source))
	}

	if len(changedDocs) > 0 {
		entries, err := r.buildEntries(ctx, changedDocs)
		if err != nil {
			return err
		}
		if err := r.upsertEntries(ctx, entries); err != nil {
			return err
		}
	}

	staleIDs := make([]string, 0)
	for id := range existing {
		if !newIDs[id] {
			staleIDs = append(staleIDs, id)
		}
	}
	return r.deleteIDs(ctx, staleIDs)
}

// Documents returns all indexed documents from Chroma.
func (r *ChromaRetriever) Documents(ctx context.Context) ([]*schema.Document, error) {
	if r == nil {
		return nil, fmt.Errorf("chroma retriever is nil")
	}

	result, err := r.collection.Get(ctx, chroma.WithInclude(chroma.IncludeDocuments, chroma.IncludeMetadatas))
	if err != nil {
		return nil, fmt.Errorf("get Chroma documents: %w", err)
	}

	return documentsFromGetResult(result), nil
}

// Retrieve returns the top documents by Chroma vector distance.
func (r *ChromaRetriever) Retrieve(ctx context.Context, query string, opts ...retriever.Option) ([]*schema.Document, error) {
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

	result, err := r.collection.Query(ctx,
		chroma.WithQueryEmbeddings(chromaembedding.NewEmbeddingFromFloat64(queryVectors[0])),
		chroma.WithNResults(topK),
		chroma.WithInclude(chroma.IncludeDocuments, chroma.IncludeMetadatas, chroma.IncludeDistances),
	)
	if err != nil {
		return nil, fmt.Errorf("query Chroma collection: %w", err)
	}

	docs := documentsFromQueryResult(result)
	if options.ScoreThreshold == nil {
		return docs, nil
	}

	filtered := make([]*schema.Document, 0, len(docs))
	for _, doc := range docs {
		if doc != nil && doc.Score() >= *options.ScoreThreshold {
			filtered = append(filtered, doc)
		}
	}
	return filtered, nil
}

// Close releases resources held by the Chroma client.
func (r *ChromaRetriever) Close() error {
	if r == nil || r.client == nil {
		return nil
	}
	return r.client.Close()
}

func (r *ChromaRetriever) buildEntries(ctx context.Context, docs []*schema.Document) ([]chromaEntry, error) {
	filtered := make([]*schema.Document, 0, len(docs))
	texts := make([]string, 0, len(docs))
	for _, doc := range docs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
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
		return []chromaEntry{}, nil
	}

	vectors, err := r.embedder.EmbedStrings(ctx, texts)
	if err != nil {
		return nil, fmt.Errorf("embed documents: %w", err)
	}
	if len(vectors) != len(filtered) {
		return nil, fmt.Errorf("embed documents: expected %d vectors, got %d", len(filtered), len(vectors))
	}

	entries := make([]chromaEntry, 0, len(filtered))
	for i, doc := range filtered {
		if len(vectors[i]) == 0 {
			return nil, fmt.Errorf("embed documents: empty vector for doc %s", doc.ID)
		}
		entries = append(entries, chromaEntry{
			doc:    cloneDocument(doc),
			vector: cloneVector(vectors[i]),
			hash:   contentHash(doc.Content),
		})
	}
	return entries, nil
}

func (r *ChromaRetriever) upsertEntries(ctx context.Context, entries []chromaEntry) error {
	if len(entries) == 0 {
		return nil
	}

	ids := make([]chroma.DocumentID, 0, len(entries))
	texts := make([]string, 0, len(entries))
	metadatas := make([]chroma.DocumentMetadata, 0, len(entries))
	embeddings := make([]chromaembedding.Embedding, 0, len(entries))

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.doc == nil {
			continue
		}

		metadata, err := chromaMetadataFromDocument(entry.doc, entry.hash)
		if err != nil {
			return err
		}

		ids = append(ids, chroma.DocumentID(entry.doc.ID))
		texts = append(texts, entry.doc.Content)
		metadatas = append(metadatas, metadata)
		embeddings = append(embeddings, chromaembedding.NewEmbeddingFromFloat64(entry.vector))
	}
	if len(ids) == 0 {
		return nil
	}

	if err := r.collection.Upsert(ctx,
		chroma.WithIDs(ids...),
		chroma.WithTexts(texts...),
		chroma.WithMetadatas(metadatas...),
		chroma.WithEmbeddings(embeddings...),
	); err != nil {
		return fmt.Errorf("upsert Chroma documents: %w", err)
	}
	return nil
}

func (r *ChromaRetriever) existingHashesBySource(ctx context.Context, source string) (map[string]string, error) {
	result, err := r.collection.Get(ctx,
		chroma.WithWhere(chroma.EqString(chromaMetaSource, source)),
		chroma.WithInclude(chroma.IncludeMetadatas),
	)
	if err != nil {
		return nil, fmt.Errorf("get existing Chroma documents for source %q: %w", source, err)
	}

	ids := result.GetIDs()
	metadatas := result.GetMetadatas()
	hashes := make(map[string]string, len(ids))
	for i, id := range ids {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		hash := ""
		if i < len(metadatas) {
			hash, _ = metadatas[i].GetString(chromaMetaContentHash)
		}
		hashes[string(id)] = hash
	}
	return hashes, nil
}

func (r *ChromaRetriever) deleteIDs(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	chromaIDs := chromaDocumentIDs(ids)
	if len(chromaIDs) == 0 {
		return nil
	}
	if err := r.collection.Delete(ctx, chroma.WithIDs(chromaIDs...)); err != nil {
		return fmt.Errorf("delete stale Chroma documents: %w", err)
	}
	return nil
}

func chromaMetadataFromDocument(doc *schema.Document, hash string) (chroma.DocumentMetadata, error) {
	metadata := make(map[string]any)
	for key, value := range doc.MetaData {
		if sanitized, ok := sanitizeMetadataValue(value); ok {
			metadata[key] = sanitized
		}
	}

	source := documentSource(doc)
	if source == "" {
		source = "unknown"
	}
	metadata[chromaMetaSource] = source
	metadata[chromaMetaContentHash] = hash

	chromaMetadata, err := chroma.NewDocumentMetadataFromMap(metadata)
	if err != nil {
		return nil, fmt.Errorf("build Chroma metadata for doc %s: %w", doc.ID, err)
	}
	return chromaMetadata, nil
}

func sanitizeMetadataValue(value any) (any, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case bool:
		return v, true
	case int:
		return int64(v), true
	case int8:
		return int64(v), true
	case int16:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case uint:
		if uint64(v) > uint64(math.MaxInt64) {
			return nil, false
		}
		return int64(v), true
	case uint8:
		return int64(v), true
	case uint16:
		return int64(v), true
	case uint32:
		return int64(v), true
	case uint64:
		if v > uint64(math.MaxInt64) {
			return nil, false
		}
		return int64(v), true
	case float32:
		return float64(v), true
	case float64:
		return v, true
	case []string, []bool, []int64, []float64:
		return v, true
	case []int:
		out := make([]int64, len(v))
		for i, item := range v {
			out[i] = int64(item)
		}
		return out, true
	case []float32:
		out := make([]float64, len(v))
		for i, item := range v {
			out[i] = float64(item)
		}
		return out, true
	default:
		return nil, false
	}
}

func documentsFromQueryResult(result chroma.QueryResult) []*schema.Document {
	if result == nil || result.CountGroups() == 0 {
		return []*schema.Document{}
	}

	idGroups := result.GetIDGroups()
	documentGroups := result.GetDocumentsGroups()
	metadataGroups := result.GetMetadatasGroups()
	distanceGroups := result.GetDistancesGroups()
	if len(idGroups) == 0 {
		return []*schema.Document{}
	}

	ids := idGroups[0]
	docs := firstDocumentGroup(documentGroups)
	metadatas := firstMetadataGroup(metadataGroups)
	distances := firstDistanceGroup(distanceGroups)

	resultDocs := make([]*schema.Document, 0, len(ids))
	for i, id := range ids {
		content := ""
		if i < len(docs) && docs[i] != nil {
			content = docs[i].ContentString()
		}
		doc := &schema.Document{
			ID:       string(id),
			Content:  content,
			MetaData: mapFromChromaMetadata(metadataAt(metadatas, i)),
		}
		if i < len(distances) {
			doc = doc.WithScore(scoreFromDistance(float64(distances[i])))
		}
		resultDocs = append(resultDocs, doc)
	}

	return resultDocs
}

func documentsFromGetResult(result chroma.GetResult) []*schema.Document {
	if result == nil {
		return []*schema.Document{}
	}

	ids := result.GetIDs()
	docs := result.GetDocuments()
	metadatas := result.GetMetadatas()

	resultDocs := make([]*schema.Document, 0, len(ids))
	for i, id := range ids {
		content := ""
		if i < len(docs) && docs[i] != nil {
			content = docs[i].ContentString()
		}
		resultDocs = append(resultDocs, &schema.Document{
			ID:       string(id),
			Content:  content,
			MetaData: mapFromChromaMetadata(metadataAt(metadatas, i)),
		})
	}
	return resultDocs
}

func firstDocumentGroup(groups []chroma.Documents) chroma.Documents {
	if len(groups) == 0 {
		return chroma.Documents{}
	}
	return groups[0]
}

func firstMetadataGroup(groups []chroma.DocumentMetadatas) chroma.DocumentMetadatas {
	if len(groups) == 0 {
		return chroma.DocumentMetadatas{}
	}
	return groups[0]
}

func firstDistanceGroup(groups []chromaembedding.Distances) chromaembedding.Distances {
	if len(groups) == 0 {
		return chromaembedding.Distances{}
	}
	return groups[0]
}

func metadataAt(metadatas chroma.DocumentMetadatas, index int) chroma.DocumentMetadata {
	if index < 0 || index >= len(metadatas) {
		return nil
	}
	return metadatas[index]
}

func mapFromChromaMetadata(metadata chroma.DocumentMetadata) map[string]any {
	result := make(map[string]any)
	if metadata == nil {
		return result
	}

	if keyer, ok := metadata.(interface{ Keys() []string }); ok {
		for _, key := range keyer.Keys() {
			if value, ok := metadata.GetRaw(key); ok {
				result[key] = unwrapChromaMetadataValue(value)
			}
		}
		return result
	}

	for _, key := range []string{chromaMetaSource, chromaMetaContentHash} {
		if value, ok := metadata.GetRaw(key); ok {
			result[key] = unwrapChromaMetadataValue(value)
		}
	}
	return result
}

func unwrapChromaMetadataValue(value any) any {
	switch v := value.(type) {
	case chroma.MetadataValue:
		if raw, ok := v.GetRaw(); ok {
			return raw
		}
	case *chroma.MetadataValue:
		if v != nil {
			if raw, ok := v.GetRaw(); ok {
				return raw
			}
		}
	}
	return value
}

func scoreFromDistance(distance float64) float64 {
	if distance < 0 {
		return 0
	}
	return 1 / (1 + distance)
}

func contentHash(content string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(content)))
	return hex.EncodeToString(sum[:])
}

func documentSource(doc *schema.Document) string {
	if doc == nil || doc.MetaData == nil {
		return ""
	}
	source, _ := doc.MetaData[chromaMetaSource].(string)
	return strings.TrimSpace(source)
}

func withDocumentSource(doc *schema.Document, source string) *schema.Document {
	cloned := cloneDocument(doc)
	if cloned.MetaData == nil {
		cloned.MetaData = make(map[string]any)
	}
	cloned.MetaData[chromaMetaSource] = source
	return cloned
}

func mapKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	return keys
}

func chromaDocumentIDs(ids []string) []chroma.DocumentID {
	result := make([]chroma.DocumentID, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id != "" {
			result = append(result, chroma.DocumentID(id))
		}
	}
	return result
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}

var _ retriever.Retriever = (*ChromaRetriever)(nil)
