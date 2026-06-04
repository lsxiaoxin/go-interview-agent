package knowledge

import (
	"context"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	chroma "github.com/amikos-tech/chroma-go/pkg/api/v2"
	chromaembedding "github.com/amikos-tech/chroma-go/pkg/embeddings"
	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

func TestChromaRetrieverIndexDocumentsGroupsBySource(t *testing.T) {
	collection := newFakeChromaCollection()
	embedder := newFakeEmbedder(map[string][]float64{
		"Redis 主从复制": {1, 0},
		"MySQL 索引":   {0, 1},
	})
	r := &ChromaRetriever{collection: collection, embedder: embedder}

	err := r.IndexDocuments(context.Background(), []*schema.Document{
		nil,
		newTestDocWithSource("redis", "Redis 主从复制", "redis.md"),
		newTestDocWithSource("mysql", "MySQL 索引", "mysql.md"),
	})
	if err != nil {
		t.Fatalf("IndexDocuments returned error: %v", err)
	}

	if collection.upsertCalls != 2 {
		t.Fatalf("expected one upsert per source, got %d", collection.upsertCalls)
	}
	if !slices.Contains(collection.upsertIDs, "redis") || !slices.Contains(collection.upsertIDs, "mysql") {
		t.Fatalf("unexpected upsert ids: %#v", collection.upsertIDs)
	}
}

func TestChromaRetrieverReplaceDocumentsBySourceSkipsUnchangedAndDeletesStale(t *testing.T) {
	collection := newFakeChromaCollection()
	collection.existingIDs = []chroma.DocumentID{"same", "stale"}
	collection.existingMetadatas = chroma.DocumentMetadatas{
		chroma.NewDocumentMetadata(
			chroma.NewStringAttribute(chromaMetaContentHash, contentHash("Redis unchanged")),
		),
		chroma.NewDocumentMetadata(
			chroma.NewStringAttribute(chromaMetaContentHash, "old-hash"),
		),
	}
	embedder := newFakeEmbedder(map[string][]float64{
		"Redis changed": {1, 0},
	})
	r := &ChromaRetriever{collection: collection, embedder: embedder}

	err := r.ReplaceDocumentsBySource(context.Background(), "redis.md", []*schema.Document{
		newTestDocWithSource("same", "Redis unchanged", "redis.md"),
		newTestDocWithSource("changed", "Redis changed", "redis.md"),
	})
	if err != nil {
		t.Fatalf("ReplaceDocumentsBySource returned error: %v", err)
	}

	if collection.upsertCalls != 1 {
		t.Fatalf("expected one upsert for changed doc, got %d", collection.upsertCalls)
	}
	if !reflect.DeepEqual(collection.upsertIDs, []string{"changed"}) {
		t.Fatalf("unexpected upsert ids: %#v", collection.upsertIDs)
	}
	if !reflect.DeepEqual(collection.deletedIDs, []string{"stale"}) {
		t.Fatalf("unexpected deleted ids: %#v", collection.deletedIDs)
	}
}

func TestChromaRetrieverReplaceDocumentsBySourceValidationAndDeleteAll(t *testing.T) {
	collection := newFakeChromaCollection()
	collection.existingIDs = []chroma.DocumentID{"old"}
	collection.existingMetadatas = chroma.DocumentMetadatas{chroma.NewDocumentMetadata()}
	r := &ChromaRetriever{collection: collection, embedder: newFakeEmbedder(nil)}

	if err := r.ReplaceDocumentsBySource(context.Background(), " ", nil); err == nil {
		t.Fatal("expected blank source error")
	}
	if err := r.ReplaceDocumentsBySource(context.Background(), "redis.md", []*schema.Document{{Content: "missing id"}}); err == nil {
		t.Fatal("expected missing document id error")
	}
	if err := r.ReplaceDocumentsBySource(context.Background(), "redis.md", nil); err != nil {
		t.Fatalf("delete all by source returned error: %v", err)
	}
	if !reflect.DeepEqual(collection.deletedIDs, []string{"old"}) {
		t.Fatalf("unexpected deleted ids: %#v", collection.deletedIDs)
	}
}

func TestChromaRetrieverBuildEntriesValidation(t *testing.T) {
	ctx := context.Background()
	t.Run("filters blank docs", func(t *testing.T) {
		r := &ChromaRetriever{embedder: newFakeEmbedder(nil)}
		got, err := r.buildEntries(ctx, []*schema.Document{nil, &schema.Document{ID: "blank", Content: " "}})
		if err != nil {
			t.Fatalf("buildEntries returned error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("expected no entries, got %#v", got)
		}
	})

	t.Run("reports vector count mismatch", func(t *testing.T) {
		r := &ChromaRetriever{embedder: &fixedEmbedder{vectors: [][]float64{{1, 0}, {0, 1}}}}
		_, err := r.buildEntries(ctx, []*schema.Document{newTestDoc("one", "one")})
		if err == nil || !strings.Contains(err.Error(), "expected 1 vectors, got 2") {
			t.Fatalf("expected vector count mismatch, got %v", err)
		}
	})

	t.Run("reports empty vector", func(t *testing.T) {
		r := &ChromaRetriever{embedder: &fixedEmbedder{vectors: [][]float64{{}}}}
		_, err := r.buildEntries(ctx, []*schema.Document{newTestDoc("one", "one")})
		if err == nil || !strings.Contains(err.Error(), "empty vector") {
			t.Fatalf("expected empty vector error, got %v", err)
		}
	})
}

func TestChromaRetrieverDocumentsAndRetrieveUseCollectionResults(t *testing.T) {
	metadata := chroma.NewDocumentMetadata(chroma.NewStringAttribute(chromaMetaSource, "redis.md"))
	queryDoc := chroma.NewTextDocument("Redis 主从复制")
	getDoc := chroma.NewTextDocument("MySQL 索引")
	collection := newFakeChromaCollection()
	collection.getResult = &chroma.GetResultImpl{
		Ids:       chroma.DocumentIDs{"mysql"},
		Documents: chroma.Documents{getDoc},
		Metadatas: chroma.DocumentMetadatas{metadata},
	}
	collection.queryResult = &chroma.QueryResultImpl{
		IDLists:        []chroma.DocumentIDs{{"redis"}},
		DocumentsLists: []chroma.Documents{{queryDoc}},
		MetadatasLists: []chroma.DocumentMetadatas{{metadata}},
		DistancesLists: []chromaembedding.Distances{{chromaembedding.Distance(1)}},
	}
	r := &ChromaRetriever{
		collection: collection,
		embedder: newFakeEmbedder(map[string][]float64{
			"Redis 同步": {1, 0},
		}),
	}

	docs, err := r.Documents(context.Background())
	if err != nil {
		t.Fatalf("Documents returned error: %v", err)
	}
	if len(docs) != 1 || docs[0].ID != "mysql" || docs[0].Content != "MySQL 索引" {
		t.Fatalf("unexpected docs: %#v", docs)
	}

	got, err := r.Retrieve(context.Background(), "Redis 同步", retriever.WithTopK(3), retriever.WithScoreThreshold(0.4))
	if err != nil {
		t.Fatalf("Retrieve returned error: %v", err)
	}
	if len(got) != 1 || got[0].ID != "redis" || got[0].Score() != 0.5 {
		t.Fatalf("unexpected query docs: %#v", got)
	}
}

func TestChromaRetrieverRetrieveValidation(t *testing.T) {
	collection := newFakeChromaCollection()
	r := &ChromaRetriever{collection: collection, embedder: newFakeEmbedder(nil)}

	got, err := r.Retrieve(context.Background(), " ")
	if err != nil {
		t.Fatalf("blank query returned error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected blank query to return no docs, got %#v", got)
	}

	got, err = r.Retrieve(context.Background(), "Redis", retriever.WithTopK(0))
	if err != nil {
		t.Fatalf("zero topK returned error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected zero topK to return no docs, got %#v", got)
	}

	r.embedder = &fixedEmbedder{vectors: [][]float64{{1}, {2}}}
	_, err = r.Retrieve(context.Background(), "Redis")
	if err == nil || !strings.Contains(err.Error(), "expected 1 vector, got 2") {
		t.Fatalf("expected query vector count mismatch, got %v", err)
	}

	r.embedder = &fixedEmbedder{vectors: [][]float64{{}}}
	_, err = r.Retrieve(context.Background(), "Redis")
	if err == nil || !strings.Contains(err.Error(), "empty vector") {
		t.Fatalf("expected empty query vector error, got %v", err)
	}
}

func TestChromaRetrieverHelpers(t *testing.T) {
	values := map[string]any{
		"string":   "value",
		"bool":     true,
		"int":      int(1),
		"int8":     int8(1),
		"int16":    int16(1),
		"int32":    int32(1),
		"int64":    int64(1),
		"uint":     uint(1),
		"uint8":    uint8(1),
		"uint16":   uint16(1),
		"uint32":   uint32(1),
		"uint64":   uint64(1),
		"float32":  float32(1.5),
		"float64":  float64(1.5),
		"strings":  []string{"a"},
		"bools":    []bool{true},
		"int64s":   []int64{1},
		"float64s": []float64{1.5},
		"ints":     []int{1, 2},
		"float32s": []float32{1.5},
	}
	for name, value := range values {
		if _, ok := sanitizeMetadataValue(value); !ok {
			t.Fatalf("expected %s metadata to be supported", name)
		}
	}
	if _, ok := sanitizeMetadataValue(uint64(math.MaxInt64) + 1); ok {
		t.Fatal("expected overflowing uint64 metadata to be rejected")
	}
	if _, ok := sanitizeMetadataValue(map[string]string{"nested": "value"}); ok {
		t.Fatal("expected nested metadata to be rejected")
	}

	doc := newTestDocWithSource("redis", "Redis", "redis.md")
	cloned := withDocumentSource(doc, "mysql.md")
	if source, _ := cloned.MetaData[chromaMetaSource].(string); source != "mysql.md" {
		t.Fatalf("unexpected cloned source: %#v", cloned.MetaData)
	}
	if source, _ := doc.MetaData[chromaMetaSource].(string); source != "redis.md" {
		t.Fatalf("original doc was mutated: %#v", doc.MetaData)
	}

	if got := mapKeys(map[string]string{"a": "1", "b": "2"}); !slices.Contains(got, "a") || !slices.Contains(got, "b") {
		t.Fatalf("unexpected map keys: %#v", got)
	}
	if got := chromaDocumentIDs([]string{" a ", "", "b"}); !reflect.DeepEqual(got, []chroma.DocumentID{"a", "b"}) {
		t.Fatalf("unexpected chroma ids: %#v", got)
	}
	if got := firstNonEmpty(" ", " a ", "b"); got != "a" {
		t.Fatalf("unexpected first non-empty value: %s", got)
	}
}

func TestChromaResultConversionHelpers(t *testing.T) {
	if len(documentsFromQueryResult(nil)) != 0 {
		t.Fatal("nil query result should convert to empty docs")
	}
	if len(documentsFromGetResult(nil)) != 0 {
		t.Fatal("nil get result should convert to empty docs")
	}
	if len(firstDocumentGroup(nil)) != 0 {
		t.Fatal("empty document group should return empty docs")
	}
	if len(firstMetadataGroup(nil)) != 0 {
		t.Fatal("empty metadata group should return empty metadata")
	}
	if len(firstDistanceGroup(nil)) != 0 {
		t.Fatal("empty distance group should return empty distances")
	}
	if metadataAt(chroma.DocumentMetadatas{}, 0) != nil {
		t.Fatal("out-of-range metadata should be nil")
	}

	metadata := chroma.NewDocumentMetadata(
		chroma.NewStringAttribute(chromaMetaSource, "redis.md"),
		chroma.NewIntAttribute("chunk", 1),
	)
	mapped := mapFromChromaMetadata(metadata)
	if mapped[chromaMetaSource] != "redis.md" || mapped["chunk"] != int64(1) {
		t.Fatalf("unexpected mapped metadata: %#v", mapped)
	}
}

type fixedEmbedder struct {
	vectors [][]float64
	err     error
}

func (e *fixedEmbedder) EmbedStrings(context.Context, []string, ...embedding.Option) ([][]float64, error) {
	if e.err != nil {
		return nil, e.err
	}
	return e.vectors, nil
}

type fakeChromaCollection struct {
	getResult         chroma.GetResult
	queryResult       chroma.QueryResult
	existingIDs       chroma.DocumentIDs
	existingMetadatas chroma.DocumentMetadatas
	upsertIDs         []string
	deletedIDs        []string
	upsertCalls       int
}

func newFakeChromaCollection() *fakeChromaCollection {
	return &fakeChromaCollection{
		getResult:   &chroma.GetResultImpl{},
		queryResult: &chroma.QueryResultImpl{},
	}
}

func (c *fakeChromaCollection) Name() string                                  { return "fake" }
func (c *fakeChromaCollection) ID() string                                    { return "fake-id" }
func (c *fakeChromaCollection) Tenant() chroma.Tenant                         { return nil }
func (c *fakeChromaCollection) Database() chroma.Database                     { return nil }
func (c *fakeChromaCollection) Metadata() chroma.CollectionMetadata           { return nil }
func (c *fakeChromaCollection) Dimension() int                                { return 0 }
func (c *fakeChromaCollection) Configuration() chroma.CollectionConfiguration { return nil }
func (c *fakeChromaCollection) Schema() *chroma.Schema                        { return nil }
func (c *fakeChromaCollection) Add(context.Context, ...chroma.CollectionAddOption) error {
	return nil
}
func (c *fakeChromaCollection) Upsert(_ context.Context, opts ...chroma.CollectionAddOption) error {
	c.upsertCalls++
	op, err := chroma.NewCollectionAddOp(opts...)
	if err != nil {
		return err
	}
	for _, id := range op.Ids {
		c.upsertIDs = append(c.upsertIDs, string(id))
	}
	return nil
}
func (c *fakeChromaCollection) Update(context.Context, ...chroma.CollectionUpdateOption) error {
	return nil
}
func (c *fakeChromaCollection) Delete(_ context.Context, opts ...chroma.CollectionDeleteOption) error {
	op, err := chroma.NewCollectionDeleteOp(opts...)
	if err != nil {
		return err
	}
	for _, id := range op.Ids {
		c.deletedIDs = append(c.deletedIDs, string(id))
	}
	return nil
}
func (c *fakeChromaCollection) Count(context.Context) (int, error) { return 0, nil }
func (c *fakeChromaCollection) ModifyName(context.Context, string) error {
	return nil
}
func (c *fakeChromaCollection) ModifyMetadata(context.Context, chroma.CollectionMetadata) error {
	return nil
}
func (c *fakeChromaCollection) ModifyConfiguration(context.Context, *chroma.UpdateCollectionConfiguration) error {
	return nil
}
func (c *fakeChromaCollection) Get(context.Context, ...chroma.CollectionGetOption) (chroma.GetResult, error) {
	if len(c.existingIDs) > 0 {
		return &chroma.GetResultImpl{
			Ids:       c.existingIDs,
			Metadatas: c.existingMetadatas,
		}, nil
	}
	return c.getResult, nil
}
func (c *fakeChromaCollection) Query(context.Context, ...chroma.CollectionQueryOption) (chroma.QueryResult, error) {
	return c.queryResult, nil
}
func (c *fakeChromaCollection) Search(context.Context, ...chroma.SearchCollectionOption) (chroma.SearchResult, error) {
	return nil, nil
}
func (c *fakeChromaCollection) Fork(context.Context, string) (chroma.Collection, error) {
	return nil, nil
}
func (c *fakeChromaCollection) ForkCount(context.Context) (int, error) { return 0, nil }
func (c *fakeChromaCollection) IndexingStatus(context.Context) (*chroma.IndexingStatus, error) {
	return nil, nil
}
func (c *fakeChromaCollection) Close() error { return nil }
