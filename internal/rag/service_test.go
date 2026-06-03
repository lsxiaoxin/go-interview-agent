package rag

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

func TestAskRetrievesDocsAndGeneratesAnswer(t *testing.T) {
	sourceDocs := []*schema.Document{
		newDoc("redis-1", "Redis 主从复制分为全量同步和增量同步。").WithScore(2),
	}
	fr := &fakeRetriever{docs: sourceDocs}
	fm := &fakeModel{response: "面试版回答：Redis 主从复制包含全量同步和增量同步。"}

	svc, err := NewService(Config{
		Retriever: fr,
		Model:     fm,
		TopK:      2,
	})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}

	got, err := svc.Ask(context.Background(), "Redis 主从复制怎么回答？")
	if err != nil {
		t.Fatalf("Ask returned error: %v", err)
	}

	if got.Answer != fm.response {
		t.Fatalf("unexpected answer: %s", got.Answer)
	}
	if len(got.Sources) != 1 || got.Sources[0].ID != "redis-1" {
		t.Fatalf("unexpected sources: %#v", got.Sources)
	}
	if fr.query != "Redis 主从复制怎么回答？" {
		t.Fatalf("unexpected retriever query: %s", fr.query)
	}
	if fr.topK != 2 {
		t.Fatalf("expected topK 2, got %d", fr.topK)
	}

	prompt := fm.lastMessages[1].Content
	if !strings.Contains(prompt, "Redis 主从复制分为全量同步和增量同步") {
		t.Fatalf("prompt does not contain retrieved content: %s", prompt)
	}
	if !strings.Contains(prompt, "【用户问题】\nRedis 主从复制怎么回答？") {
		t.Fatalf("prompt does not contain question: %s", prompt)
	}
}

func TestAskUsesDefaultTopK(t *testing.T) {
	fr := &fakeRetriever{}
	fm := &fakeModel{response: "ok"}

	svc, err := NewService(Config{
		Retriever: fr,
		Model:     fm,
	})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}

	if _, err := svc.Ask(context.Background(), "Redis"); err != nil {
		t.Fatalf("Ask returned error: %v", err)
	}
	if fr.topK != defaultTopK {
		t.Fatalf("expected default topK %d, got %d", defaultTopK, fr.topK)
	}
}

func TestAskRejectsBlankQuestion(t *testing.T) {
	svc, err := NewService(Config{
		Retriever: &fakeRetriever{},
		Model:     &fakeModel{response: "ok"},
	})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}

	_, err = svc.Ask(context.Background(), "  ")
	if err == nil {
		t.Fatal("expected blank question error")
	}
}

func TestNewServiceRequiresDependencies(t *testing.T) {
	if _, err := NewService(Config{Model: &fakeModel{}}); err == nil {
		t.Fatal("expected missing retriever error")
	}
	if _, err := NewService(Config{Retriever: &fakeRetriever{}}); err == nil {
		t.Fatal("expected missing model error")
	}
}

func TestAskWrapsRetrieverError(t *testing.T) {
	svc, err := NewService(Config{
		Retriever: &fakeRetriever{err: errors.New("boom")},
		Model:     &fakeModel{response: "ok"},
	})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}

	_, err = svc.Ask(context.Background(), "Redis")
	if err == nil || !strings.Contains(err.Error(), "retrieve documents") {
		t.Fatalf("expected wrapped retriever error, got %v", err)
	}
}

type fakeRetriever struct {
	docs  []*schema.Document
	err   error
	query string
	topK  int
}

func (r *fakeRetriever) Retrieve(_ context.Context, query string, opts ...retriever.Option) ([]*schema.Document, error) {
	r.query = query
	options := retriever.GetCommonOptions(&retriever.Options{}, opts...)
	if options.TopK != nil {
		r.topK = *options.TopK
	}
	return r.docs, r.err
}

type fakeModel struct {
	response     string
	lastMessages []*schema.Message
}

func (m *fakeModel) Generate(_ context.Context, input []*schema.Message, _ ...model.Option) (*schema.Message, error) {
	m.lastMessages = input
	return schema.AssistantMessage(m.response, nil), nil
}

func (m *fakeModel) Stream(context.Context, []*schema.Message, ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, errors.New("not implemented")
}

func newDoc(id string, content string) *schema.Document {
	return &schema.Document{
		ID:      id,
		Content: content,
		MetaData: map[string]any{
			"source": "redis.md",
		},
	}
}
