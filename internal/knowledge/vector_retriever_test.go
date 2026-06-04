package knowledge

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

func TestVectorRetrieverRetrieveReturnsSemanticTopMatches(t *testing.T) {
	docs := []*schema.Document{
		newTestDoc("redis-replication", "主从复制分为全量同步和增量同步。"),
		newTestDoc("mysql-index", "B+ 树索引适合范围查询。"),
		newTestDoc("golang-gmp", "GMP 调度负责 goroutine 运行。"),
	}
	embedder := newFakeEmbedder(map[string][]float64{
		"主从复制分为全量同步和增量同步。":       {1, 0},
		"B+ 树索引适合范围查询。":          {0, 1},
		"GMP 调度负责 goroutine 运行。": {0.2, 0.8},
		"从库第一次同步流程是什么？":          {0.98, 0.02},
	})

	r, err := NewVectorRetriever(context.Background(), docs, embedder)
	if err != nil {
		t.Fatalf("NewVectorRetriever returned error: %v", err)
	}

	got, err := r.Retrieve(context.Background(), "从库第一次同步流程是什么？", retriever.WithTopK(2))
	if err != nil {
		t.Fatalf("Retrieve returned error: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 docs, got %d", len(got))
	}
	if got[0].ID != "redis-replication" {
		t.Fatalf("expected redis-replication first, got %s", got[0].ID)
	}
	if got[0].Score() <= got[1].Score() {
		t.Fatalf("expected first score > second score, got %v <= %v", got[0].Score(), got[1].Score())
	}
}

func TestVectorRetrieverRetrieveSupportsScoreThreshold(t *testing.T) {
	docs := []*schema.Document{
		newTestDoc("redis-replication", "Redis 主从复制"),
		newTestDoc("mysql-index", "MySQL 索引"),
	}
	embedder := newFakeEmbedder(map[string][]float64{
		"Redis 主从复制": {1, 0},
		"MySQL 索引":   {0, 1},
		"Redis 同步":   {1, 0},
	})
	r, err := NewVectorRetriever(context.Background(), docs, embedder)
	if err != nil {
		t.Fatalf("NewVectorRetriever returned error: %v", err)
	}

	got, err := r.Retrieve(context.Background(), "Redis 同步", retriever.WithTopK(2), retriever.WithScoreThreshold(0.8))
	if err != nil {
		t.Fatalf("Retrieve returned error: %v", err)
	}

	if len(got) != 1 || got[0].ID != "redis-replication" {
		t.Fatalf("unexpected retrieved docs: %#v", got)
	}
}

func TestVectorRetrieverRetrieveReturnsEmptyForBlankQuery(t *testing.T) {
	r, err := NewVectorRetriever(context.Background(), []*schema.Document{
		newTestDoc("redis-replication", "Redis 主从复制"),
	}, newFakeEmbedder(map[string][]float64{
		"Redis 主从复制": {1, 0},
	}))
	if err != nil {
		t.Fatalf("NewVectorRetriever returned error: %v", err)
	}

	got, err := r.Retrieve(context.Background(), "   ")
	if err != nil {
		t.Fatalf("Retrieve returned error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty result, got %d docs", len(got))
	}
}

func TestVectorRetrieverReplaceDocumentsBySource(t *testing.T) {
	embedder := newFakeEmbedder(map[string][]float64{
		"Redis 旧内容": {1, 0},
		"MySQL 索引":  {0, 1},
		"Redis 新内容": {0.9, 0.1},
		"Redis":     {1, 0},
	})
	r, err := NewVectorRetriever(context.Background(), []*schema.Document{
		newTestDocWithSource("redis-old", "Redis 旧内容", "redis.md"),
		newTestDocWithSource("mysql", "MySQL 索引", "mysql.md"),
	}, embedder)
	if err != nil {
		t.Fatalf("NewVectorRetriever returned error: %v", err)
	}

	if err := r.ReplaceDocumentsBySource(context.Background(), "redis.md", []*schema.Document{
		newTestDocWithSource("redis-new", "Redis 新内容", "redis.md"),
	}); err != nil {
		t.Fatalf("ReplaceDocumentsBySource returned error: %v", err)
	}

	docs := r.Documents()
	if len(docs) != 2 {
		t.Fatalf("expected 2 docs, got %d", len(docs))
	}
	for _, doc := range docs {
		if doc.ID == "redis-old" {
			t.Fatal("old redis document should be removed")
		}
	}

	got, err := r.Retrieve(context.Background(), "Redis", retriever.WithTopK(1))
	if err != nil {
		t.Fatalf("Retrieve returned error: %v", err)
	}
	if len(got) != 1 || got[0].ID != "redis-new" {
		t.Fatalf("expected redis-new to be indexed, got %#v", got)
	}
}

func TestVectorRetrieverReplaceKeepsOldIndexOnEmbeddingFailure(t *testing.T) {
	embedder := newFakeEmbedder(map[string][]float64{
		"Redis 旧内容": {1, 0},
		"Redis":     {1, 0},
	})
	r, err := NewVectorRetriever(context.Background(), []*schema.Document{
		newTestDocWithSource("redis-old", "Redis 旧内容", "redis.md"),
	}, embedder)
	if err != nil {
		t.Fatalf("NewVectorRetriever returned error: %v", err)
	}

	err = r.ReplaceDocumentsBySource(context.Background(), "redis.md", []*schema.Document{
		newTestDocWithSource("redis-new", "Redis 新内容", "redis.md"),
	})
	if err == nil {
		t.Fatal("expected embedding failure")
	}

	got, err := r.Retrieve(context.Background(), "Redis")
	if err != nil {
		t.Fatalf("Retrieve returned error: %v", err)
	}
	if len(got) != 1 || got[0].ID != "redis-old" {
		t.Fatalf("old index should remain after failed replace, got %#v", got)
	}
}

func TestVectorRetrieverReportsEmbeddingErrors(t *testing.T) {
	_, err := NewVectorRetriever(context.Background(), []*schema.Document{
		newTestDoc("redis-replication", "Redis 主从复制"),
	}, &fakeEmbedder{err: errors.New("embed failed")})
	if err == nil {
		t.Fatal("expected embedding error")
	}

	r, err := NewVectorRetriever(context.Background(), nil, newFakeEmbedder(nil))
	if err != nil {
		t.Fatalf("NewVectorRetriever returned error: %v", err)
	}
	_, err = r.Retrieve(context.Background(), "Redis")
	if err == nil {
		t.Fatal("expected query embedding error")
	}
}

func TestCosineSimilarity(t *testing.T) {
	got := cosineSimilarity([]float64{1, 1}, []float64{1, 0})
	want := 1 / math.Sqrt2
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("cosineSimilarity() = %v, want %v", got, want)
	}
	if cosineSimilarity([]float64{1}, []float64{1, 2}) != 0 {
		t.Fatal("expected mismatched dimensions to score 0")
	}
}

type fakeEmbedder struct {
	vectors map[string][]float64
	calls   [][]string
	err     error
}

func newFakeEmbedder(vectors map[string][]float64) *fakeEmbedder {
	return &fakeEmbedder{vectors: vectors}
}

func (e *fakeEmbedder) EmbedStrings(_ context.Context, texts []string, _ ...embedding.Option) ([][]float64, error) {
	e.calls = append(e.calls, append([]string(nil), texts...))
	if e.err != nil {
		return nil, e.err
	}

	result := make([][]float64, 0, len(texts))
	for _, text := range texts {
		vector, ok := e.vectors[text]
		if !ok {
			return nil, errors.New("missing fake vector: " + text)
		}
		result = append(result, cloneVector(vector))
	}
	return result, nil
}

func TestFakeEmbedderRecordsCalls(t *testing.T) {
	embedder := newFakeEmbedder(map[string][]float64{"a": {1}})
	_, err := embedder.EmbedStrings(context.Background(), []string{"a"})
	if err != nil {
		t.Fatalf("EmbedStrings returned error: %v", err)
	}
	if !reflect.DeepEqual(embedder.calls, [][]string{{"a"}}) {
		t.Fatalf("unexpected calls: %#v", embedder.calls)
	}
}
