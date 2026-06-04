package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

func TestRunUsesDefaultQuestionAndWritesOutput(t *testing.T) {
	oldChatModel := newChatModelFromEnv
	oldEmbedding := newEmbeddingFromEnv
	t.Cleanup(func() {
		newChatModelFromEnv = oldChatModel
		newEmbeddingFromEnv = oldEmbedding
	})

	var embeddedTexts []string
	newChatModelFromEnv = func(context.Context) (model.BaseChatModel, error) {
		return &fakeChatModel{answer: "Redis 主从复制用于数据复制。"}, nil
	}
	newEmbeddingFromEnv = func(context.Context) (embedding.Embedder, error) {
		return &fakeEmbedder{
			vectors: [][]float64{{0.1, 0.2, 0.3}},
			texts:   &embeddedTexts,
		}, nil
	}

	var out bytes.Buffer
	if err := run(context.Background(), nil, &out); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	if len(embeddedTexts) != 1 || !strings.Contains(embeddedTexts[0], "Redis 主从复制") {
		t.Fatalf("unexpected embedded text: %#v", embeddedTexts)
	}
	if !strings.Contains(out.String(), "embedding ok: dimensions=3") || !strings.Contains(out.String(), "Redis 主从复制用于数据复制") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestRunReportsModelAndEmbeddingErrors(t *testing.T) {
	oldChatModel := newChatModelFromEnv
	oldEmbedding := newEmbeddingFromEnv
	t.Cleanup(func() {
		newChatModelFromEnv = oldChatModel
		newEmbeddingFromEnv = oldEmbedding
	})

	newChatModelFromEnv = func(context.Context) (model.BaseChatModel, error) {
		return nil, errors.New("missing model")
	}
	if err := run(context.Background(), []string{"Redis"}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected chat model error")
	}

	newChatModelFromEnv = func(context.Context) (model.BaseChatModel, error) {
		return &fakeChatModel{answer: "ok"}, nil
	}
	newEmbeddingFromEnv = func(context.Context) (embedding.Embedder, error) {
		return &fakeEmbedder{err: errors.New("embedder failed")}, nil
	}
	err := run(context.Background(), []string{"Redis"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "embedding failed") {
		t.Fatalf("expected embedding error, got %v", err)
	}

	newEmbeddingFromEnv = func(context.Context) (embedding.Embedder, error) {
		return &fakeEmbedder{vectors: [][]float64{{}}}, nil
	}
	err = run(context.Background(), []string{"Redis"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "empty vector") {
		t.Fatalf("expected empty vector error, got %v", err)
	}
}

type fakeChatModel struct {
	answer string
	err    error
}

func (m *fakeChatModel) Generate(context.Context, []*schema.Message, ...model.Option) (*schema.Message, error) {
	if m.err != nil {
		return nil, m.err
	}
	return schema.AssistantMessage(m.answer, nil), nil
}

func (m *fakeChatModel) Stream(context.Context, []*schema.Message, ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, errors.New("not implemented")
}

type fakeEmbedder struct {
	vectors [][]float64
	texts   *[]string
	err     error
}

func (e *fakeEmbedder) EmbedStrings(_ context.Context, texts []string, _ ...embedding.Option) ([][]float64, error) {
	if e.texts != nil {
		*e.texts = append(*e.texts, texts...)
	}
	if e.err != nil {
		return nil, e.err
	}
	return e.vectors, nil
}
