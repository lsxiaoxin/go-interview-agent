package knowledge

import (
	"context"
	"reflect"
	"testing"

	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

func TestSimpleRetrieverRetrieveReturnsTopMatches(t *testing.T) {
	docs := []*schema.Document{
		newTestDoc("redis-replication", "Redis 主从复制包含全量同步和增量同步，从库会向主库发送同步请求。"),
		newTestDoc("redis-sentinel", "Redis 哨兵机制会监控 master，并在故障时完成主从切换。"),
		newTestDoc("mysql-index", "MySQL InnoDB 常用 B+ 树索引，适合范围查询。"),
		newTestDoc("redis-cluster", "Redis Cluster 使用 16384 个 hash slot 做数据分片。"),
	}

	r := NewSimpleRetriever(docs)

	got, err := r.Retrieve(context.Background(), "Redis，主从复制，全量同步？")
	if err != nil {
		t.Fatalf("Retrieve returned error: %v", err)
	}

	if len(got) != 3 {
		t.Fatalf("expected 3 docs, got %d", len(got))
	}
	if got[0].ID != "redis-replication" {
		t.Fatalf("expected redis-replication first, got %s", got[0].ID)
	}
	if got[0].Score() != 3 {
		t.Fatalf("expected first doc score 3, got %v", got[0].Score())
	}
}

func TestSimpleRetrieverRetrieveSupportsTopKOption(t *testing.T) {
	r := NewSimpleRetriever([]*schema.Document{
		newTestDoc("redis-replication", "Redis 主从复制 全量同步"),
		newTestDoc("redis-sentinel", "Redis 哨兵机制"),
	})

	got, err := r.Retrieve(context.Background(), "Redis", retriever.WithTopK(1))
	if err != nil {
		t.Fatalf("Retrieve returned error: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 doc, got %d", len(got))
	}
	if got[0].ID != "redis-replication" {
		t.Fatalf("expected stable original order, got %s", got[0].ID)
	}
}

func TestSimpleRetrieverRetrieveReturnsEmptyForBlankQuery(t *testing.T) {
	r := NewSimpleRetriever([]*schema.Document{
		newTestDoc("redis-replication", "Redis 主从复制"),
	})

	got, err := r.Retrieve(context.Background(), "   ")
	if err != nil {
		t.Fatalf("Retrieve returned error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty result, got %d docs", len(got))
	}
}

func TestSimpleRetrieverAddDocuments(t *testing.T) {
	r := NewSimpleRetriever([]*schema.Document{
		newTestDoc("redis-replication", "Redis 主从复制"),
	})

	r.AddDocuments([]*schema.Document{
		newTestDoc("mysql-index", "MySQL B+ 树索引"),
	})

	docs := r.Documents()
	if len(docs) != 2 {
		t.Fatalf("expected 2 docs, got %d", len(docs))
	}

	got, err := r.Retrieve(context.Background(), "MySQL")
	if err != nil {
		t.Fatalf("Retrieve returned error: %v", err)
	}
	if len(got) != 1 || got[0].ID != "mysql-index" {
		t.Fatalf("unexpected retrieved docs: %#v", got)
	}
}

func TestSimpleRetrieverReplaceDocumentsBySource(t *testing.T) {
	r := NewSimpleRetriever([]*schema.Document{
		newTestDocWithSource("redis-old", "Redis 旧内容", "redis.md"),
		newTestDocWithSource("mysql", "MySQL 索引", "mysql.md"),
	})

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
}

func TestTokenizeSplitsPunctuationAndDeduplicates(t *testing.T) {
	got := tokenize("Redis，Redis 主从复制怎么回答？全量同步、增量同步。")
	want := []string{"redis", "主从复制怎么回答", "全量同步", "增量同步"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("tokenize() = %#v, want %#v", got, want)
	}
}

func newTestDoc(id string, content string) *schema.Document {
	return newTestDocWithSource(id, content, "test")
}

func newTestDocWithSource(id string, content string, source string) *schema.Document {
	return &schema.Document{
		ID:      id,
		Content: content,
		MetaData: map[string]any{
			"source": source,
		},
	}
}
