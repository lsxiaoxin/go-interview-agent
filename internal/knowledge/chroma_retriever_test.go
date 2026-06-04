package knowledge

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

func TestContentHashTrimsWhitespace(t *testing.T) {
	if contentHash(" Redis 主从复制 ") != contentHash("Redis 主从复制") {
		t.Fatal("expected content hash to ignore surrounding whitespace")
	}
}

func TestScoreFromDistance(t *testing.T) {
	if scoreFromDistance(0) != 1 {
		t.Fatalf("expected zero distance to score 1")
	}
	if got := scoreFromDistance(1); got != 0.5 {
		t.Fatalf("scoreFromDistance(1) = %v, want 0.5", got)
	}
	if scoreFromDistance(-1) != 0 {
		t.Fatal("expected negative distance to score 0")
	}
}

func TestChromaMetadataFromDocumentKeepsSupportedFields(t *testing.T) {
	doc := &schema.Document{
		ID:      "redis",
		Content: "Redis 主从复制",
		MetaData: map[string]any{
			"source":      "redis.md",
			"chapter":     "redis",
			"chunk_index": 1,
			"ignored":     map[string]string{"nested": "value"},
		},
	}

	metadata, err := chromaMetadataFromDocument(doc, contentHash(doc.Content))
	if err != nil {
		t.Fatalf("chromaMetadataFromDocument returned error: %v", err)
	}

	if got, ok := metadata.GetString("source"); !ok || got != "redis.md" {
		t.Fatalf("source metadata = %q, %v; want redis.md, true", got, ok)
	}
	if got, ok := metadata.GetString("chapter"); !ok || got != "redis" {
		t.Fatalf("chapter metadata = %q, %v; want redis, true", got, ok)
	}
	if got, ok := metadata.GetInt("chunk_index"); !ok || got != 1 {
		t.Fatalf("chunk_index metadata = %d, %v; want 1, true", got, ok)
	}
	if _, ok := metadata.GetRaw("ignored"); ok {
		t.Fatal("unsupported nested metadata should be dropped")
	}
	if got, ok := metadata.GetString(chromaMetaContentHash); !ok || got == "" {
		t.Fatalf("content_hash metadata = %q, %v; want non-empty, true", got, ok)
	}
}

func TestChromaRetrieverIntegration(t *testing.T) {
	if os.Getenv("CHROMA_INTEGRATION") != "1" {
		t.Skip("set CHROMA_INTEGRATION=1 to run against a local Chroma server")
	}

	ctx := context.Background()
	collection := "go_interview_agent_test_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	embedder := newFakeEmbedder(map[string][]float64{
		"Redis 主从复制": {1, 0},
		"MySQL 索引":   {0, 1},
		"Redis 同步":   {1, 0},
	})

	r, err := NewChromaRetriever(ctx, []*schema.Document{
		newTestDocWithSource("redis", "Redis 主从复制", "redis.md"),
		newTestDocWithSource("mysql", "MySQL 索引", "mysql.md"),
	}, embedder, ChromaConfig{
		URL:        os.Getenv("CHROMA_URL"),
		Collection: collection,
	})
	if err != nil {
		t.Fatalf("NewChromaRetriever returned error: %v", err)
	}
	defer r.Close()
	defer r.client.DeleteCollection(ctx, collection)

	got, err := r.Retrieve(ctx, "Redis 同步", retriever.WithTopK(1))
	if err != nil {
		t.Fatalf("Retrieve returned error: %v", err)
	}
	if len(got) != 1 || got[0].ID != "redis" {
		t.Fatalf("expected redis result, got %#v", got)
	}
	if source, _ := got[0].MetaData["source"].(string); source != "redis.md" {
		t.Fatalf("expected redis source metadata, got %#v", got[0].MetaData)
	}

	if err := r.ReplaceDocumentsBySource(ctx, "redis.md", []*schema.Document{
		newTestDocWithSource("redis-new", "Redis 主从复制", "redis.md"),
	}); err != nil {
		t.Fatalf("ReplaceDocumentsBySource returned error: %v", err)
	}
}
