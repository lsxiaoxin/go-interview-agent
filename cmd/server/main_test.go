package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

func TestRunRejectsInvalidTopK(t *testing.T) {
	err := run(context.Background(), ":0", t.TempDir(), 0, defaultRetrieverMode)
	if err == nil {
		t.Fatal("expected invalid top-k error")
	}
	if !strings.Contains(err.Error(), "invalid -top-k 0") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunRejectsInvalidRetrieverMode(t *testing.T) {
	err := run(context.Background(), ":0", t.TempDir(), 3, "bad")
	if err == nil {
		t.Fatal("expected invalid retriever error")
	}
	if !strings.Contains(err.Error(), "invalid -retriever") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunReportsMissingNotesDir(t *testing.T) {
	missingDir := filepath.Join(t.TempDir(), "missing")

	err := run(context.Background(), ":0", missingDir, 3, defaultRetrieverMode)
	if err == nil {
		t.Fatal("expected missing notes dir error")
	}
	if !strings.Contains(err.Error(), "-data") || !strings.Contains(err.Error(), defaultDataDir) {
		t.Fatalf("expected -data hint and default dir, got %v", err)
	}
}

func TestRunReportsEmptyNotesDir(t *testing.T) {
	err := run(context.Background(), ":0", t.TempDir(), 3, defaultRetrieverMode)
	if err == nil {
		t.Fatal("expected empty notes dir error")
	}
	if !strings.Contains(err.Error(), ".md or .txt") {
		t.Fatalf("expected Markdown/TXT hint, got %v", err)
	}
}

func TestRunBuildsAgentServerWithInjectedDependencies(t *testing.T) {
	oldChatModel := newChatModelFromEnv
	oldEmbedding := newEmbeddingFromEnv
	oldRunHTTPServer := runHTTPServer
	t.Cleanup(func() {
		newChatModelFromEnv = oldChatModel
		newEmbeddingFromEnv = oldEmbedding
		runHTTPServer = oldRunHTTPServer
	})

	newChatModelFromEnv = func(context.Context) (model.ToolCallingChatModel, error) {
		return &fakeToolCallingModel{}, nil
	}
	newEmbeddingFromEnv = func(context.Context) (embedding.Embedder, error) {
		return &fakeEmbedder{vectors: map[string][]float64{
			"Redis 主从复制": {1, 0},
		}}, nil
	}
	var gotAddr string
	runHTTPServer = func(_ *gin.Engine, addr string) error {
		gotAddr = addr
		return nil
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "redis.md"), []byte("Redis 主从复制"), 0o600); err != nil {
		t.Fatalf("write note: %v", err)
	}

	if err := run(context.Background(), ":0", dir, 1, retrieverModeMemory); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if gotAddr != ":0" {
		t.Fatalf("server did not receive listen addr, got %q", gotAddr)
	}
}

func TestRunReportsModelAndEmbeddingErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "redis.md"), []byte("Redis 主从复制"), 0o600); err != nil {
		t.Fatalf("write note: %v", err)
	}

	oldChatModel := newChatModelFromEnv
	oldEmbedding := newEmbeddingFromEnv
	t.Cleanup(func() {
		newChatModelFromEnv = oldChatModel
		newEmbeddingFromEnv = oldEmbedding
	})

	newChatModelFromEnv = func(context.Context) (model.ToolCallingChatModel, error) {
		return nil, errors.New("missing model")
	}
	if err := run(context.Background(), ":0", dir, 1, retrieverModeMemory); err == nil {
		t.Fatal("expected chat model error")
	}

	newChatModelFromEnv = func(context.Context) (model.ToolCallingChatModel, error) {
		return &fakeToolCallingModel{}, nil
	}
	newEmbeddingFromEnv = func(context.Context) (embedding.Embedder, error) {
		return nil, errors.New("missing embedding")
	}
	if err := run(context.Background(), ":0", dir, 1, retrieverModeMemory); err == nil {
		t.Fatal("expected embedding error")
	}
}

func TestNewRetrieverMemoryIndexesDocuments(t *testing.T) {
	docs := []*schema.Document{
		{
			ID:      "redis",
			Content: "Redis 主从复制",
			MetaData: map[string]any{
				"source": "redis.md",
			},
		},
	}
	embedder := &fakeEmbedder{vectors: map[string][]float64{
		"Redis 主从复制": {1, 0},
		"Redis 同步":   {1, 0},
	}}

	r, err := newRetriever(context.Background(), retrieverModeMemory, docs, embedder)
	if err != nil {
		t.Fatalf("newRetriever returned error: %v", err)
	}

	got, err := r.Retrieve(context.Background(), "Redis 同步", retriever.WithTopK(1))
	if err != nil {
		t.Fatalf("Retrieve returned error: %v", err)
	}
	if len(got) != 1 || got[0].ID != "redis" {
		t.Fatalf("unexpected retrieved docs: %#v", got)
	}
}

func TestNewRetrieverRejectsUnknownMode(t *testing.T) {
	_, err := newRetriever(context.Background(), "bad", nil, &fakeEmbedder{})
	if err == nil || !strings.Contains(err.Error(), "invalid -retriever") {
		t.Fatalf("expected invalid retriever error, got %v", err)
	}
}

func TestValidateNotesDirRejectsBlankAndFile(t *testing.T) {
	if err := validateNotesDir(" "); err == nil {
		t.Fatal("expected blank data dir error")
	}
	file := filepath.Join(t.TempDir(), "redis.md")
	if err := os.WriteFile(file, []byte("Redis"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := validateNotesDir(file); err == nil {
		t.Fatal("expected file path error")
	}
}

type fakeEmbedder struct {
	vectors map[string][]float64
}

func (e *fakeEmbedder) EmbedStrings(_ context.Context, texts []string, _ ...embedding.Option) ([][]float64, error) {
	result := make([][]float64, 0, len(texts))
	for _, text := range texts {
		vector := e.vectors[text]
		result = append(result, vector)
	}
	return result, nil
}

type fakeToolCallingModel struct{}

func (m *fakeToolCallingModel) Generate(context.Context, []*schema.Message, ...model.Option) (*schema.Message, error) {
	return schema.AssistantMessage("ok", nil), nil
}

func (m *fakeToolCallingModel) Stream(context.Context, []*schema.Message, ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, errors.New("not implemented")
}

func (m *fakeToolCallingModel) WithTools([]*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	return m, nil
}
