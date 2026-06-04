package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

func TestShouldExit(t *testing.T) {
	tests := map[string]bool{
		"exit":   true,
		" quit ": true,
		":q":     true,
		"Redis":  false,
	}

	for input, want := range tests {
		if got := shouldExit(input); got != want {
			t.Fatalf("shouldExit(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestPrintSources(t *testing.T) {
	var out bytes.Buffer
	doc := (&schema.Document{
		ID:      "redis.md#chunk-1",
		Content: "Redis 主从复制",
		MetaData: map[string]any{
			"source": "data/uploads/redis.md",
		},
	}).WithScore(2)

	printSources(&out, []*schema.Document{doc})

	got := out.String()
	if !strings.Contains(got, "data/uploads/redis.md") {
		t.Fatalf("expected source path in output, got %q", got)
	}
	if !strings.Contains(got, "score=2") {
		t.Fatalf("expected score in output, got %q", got)
	}
}

func TestRunAnswersQuestionWithInjectedDependencies(t *testing.T) {
	oldChatModel := newChatModelFromEnv
	oldEmbedding := newEmbeddingFromEnv
	t.Cleanup(func() {
		newChatModelFromEnv = oldChatModel
		newEmbeddingFromEnv = oldEmbedding
	})

	newChatModelFromEnv = func(context.Context) (model.BaseChatModel, error) {
		return &fakeChatModel{answer: "面试版回答：Redis 主从复制包含全量同步和增量同步。"}, nil
	}
	newEmbeddingFromEnv = func(context.Context) (embedding.Embedder, error) {
		return &fakeEmbedder{vectors: map[string][]float64{
			"# Redis\n\nRedis 主从复制。": {1, 0},
			"Redis 主从复制怎么回答？":        {1, 0},
		}}, nil
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "redis.md"), []byte("# Redis\n\nRedis 主从复制。"), 0o600); err != nil {
		t.Fatalf("write note: %v", err)
	}

	var out bytes.Buffer
	err := run(context.Background(), strings.NewReader("Redis 主从复制怎么回答？\nexit\n"), &out, dir, 1)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	got := out.String()
	if !strings.Contains(got, "Loaded 1 chunks") {
		t.Fatalf("expected loaded message, got %q", got)
	}
	if !strings.Contains(got, "面试版回答") {
		t.Fatalf("expected model answer, got %q", got)
	}
	if !strings.Contains(got, "Bye.") {
		t.Fatalf("expected exit message, got %q", got)
	}
}

func TestRunReportsDependencyErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "redis.md"), []byte("Redis 主从复制。"), 0o600); err != nil {
		t.Fatalf("write note: %v", err)
	}

	oldChatModel := newChatModelFromEnv
	oldEmbedding := newEmbeddingFromEnv
	t.Cleanup(func() {
		newChatModelFromEnv = oldChatModel
		newEmbeddingFromEnv = oldEmbedding
	})

	newChatModelFromEnv = func(context.Context) (model.BaseChatModel, error) {
		return nil, errors.New("missing model")
	}
	if err := run(context.Background(), strings.NewReader(""), &bytes.Buffer{}, dir, 1); err == nil {
		t.Fatal("expected chat model error")
	}

	newChatModelFromEnv = func(context.Context) (model.BaseChatModel, error) {
		return &fakeChatModel{answer: "ok"}, nil
	}
	newEmbeddingFromEnv = func(context.Context) (embedding.Embedder, error) {
		return nil, errors.New("missing embedding")
	}
	if err := run(context.Background(), strings.NewReader(""), &bytes.Buffer{}, dir, 1); err == nil {
		t.Fatal("expected embedding error")
	}
}

func TestRunRejectsInvalidTopK(t *testing.T) {
	err := run(context.Background(), strings.NewReader(""), &bytes.Buffer{}, t.TempDir(), 0)
	if err == nil {
		t.Fatal("expected invalid top-k error")
	}
	if !strings.Contains(err.Error(), "invalid -top-k 0") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunReportsMissingNotesDir(t *testing.T) {
	missingDir := filepath.Join(t.TempDir(), "missing")

	err := run(context.Background(), strings.NewReader(""), &bytes.Buffer{}, missingDir, 3)
	if err == nil {
		t.Fatal("expected missing notes dir error")
	}
	if !strings.Contains(err.Error(), "-data") || !strings.Contains(err.Error(), defaultDataDir) {
		t.Fatalf("expected -data hint and default dir, got %v", err)
	}
}

func TestRunReportsEmptyNotesDir(t *testing.T) {
	err := run(context.Background(), strings.NewReader(""), &bytes.Buffer{}, t.TempDir(), 3)
	if err == nil {
		t.Fatal("expected empty notes dir error")
	}
	if !strings.Contains(err.Error(), ".md or .txt") {
		t.Fatalf("expected Markdown/TXT hint, got %v", err)
	}
}

type fakeChatModel struct {
	answer string
}

func (m *fakeChatModel) Generate(context.Context, []*schema.Message, ...model.Option) (*schema.Message, error) {
	return schema.AssistantMessage(m.answer, nil), nil
}

func (m *fakeChatModel) Stream(context.Context, []*schema.Message, ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, errors.New("not implemented")
}

type fakeEmbedder struct {
	vectors map[string][]float64
}

func (e *fakeEmbedder) EmbedStrings(_ context.Context, texts []string, _ ...embedding.Option) ([][]float64, error) {
	result := make([][]float64, 0, len(texts))
	for _, text := range texts {
		vector, ok := e.vectors[text]
		if !ok {
			return nil, errors.New("missing vector: " + text)
		}
		result = append(result, vector)
	}
	return result, nil
}
