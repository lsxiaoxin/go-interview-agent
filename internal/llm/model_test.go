package llm

import (
	"context"
	"strings"
	"testing"
)

func TestNewChatModelReportsMissingAPIKey(t *testing.T) {
	_, err := NewChatModel(context.Background(), Config{
		Model: "test-model",
	})
	if err == nil {
		t.Fatal("expected missing OPENAI_API_KEY error")
	}
	if !strings.Contains(err.Error(), `export OPENAI_API_KEY=`) {
		t.Fatalf("expected export hint, got %v", err)
	}
}

func TestNewChatModelReportsMissingModel(t *testing.T) {
	_, err := NewChatModel(context.Background(), Config{
		APIKey: "test-key",
	})
	if err == nil {
		t.Fatal("expected missing OPENAI_MODEL error")
	}
	if !strings.Contains(err.Error(), `export OPENAI_MODEL=`) {
		t.Fatalf("expected export hint, got %v", err)
	}
}

func TestNewEmbeddingReportsMissingAPIKey(t *testing.T) {
	_, err := NewEmbedding(context.Background(), EmbeddingConfig{
		Model: "test-embedding-model",
	})
	if err == nil {
		t.Fatal("expected missing Ark API key error")
	}
	if !strings.Contains(err.Error(), `export ARK_API_KEY=`) {
		t.Fatalf("expected export hint, got %v", err)
	}
}

func TestEmbeddingConfigFromEnv(t *testing.T) {
	t.Setenv("ARK_API_KEY", "")
	t.Setenv("OPENAI_EMBEDDING_MODEL", "")
	t.Setenv("APR_API_KEY", "test-key")
	t.Setenv("ARK_EMBEDDING_MODEL", "test-embedding-model")
	t.Setenv("ARK_EMBEDDING_URL", "http://localhost:11434/api/v3/embeddings/multimodal")

	cfg := EmbeddingConfigFromEnv()

	if cfg.APIKey != "test-key" {
		t.Fatalf("unexpected APIKey: %s", cfg.APIKey)
	}
	if cfg.Model != "test-embedding-model" {
		t.Fatalf("unexpected Model: %s", cfg.Model)
	}
	if cfg.EndpointURL != "http://localhost:11434/api/v3/embeddings/multimodal" {
		t.Fatalf("unexpected EndpointURL: %s", cfg.EndpointURL)
	}
}

func TestEmbeddingConfigFromEnvUsesArkAPIKeyBeforeAPR(t *testing.T) {
	t.Setenv("ARK_API_KEY", "ark-key")
	t.Setenv("APR_API_KEY", "apr-key")
	t.Setenv("ARK_EMBEDDING_MODEL", "")
	t.Setenv("ARK_EMBEDDING_URL", "")
	t.Setenv("OPENAI_EMBEDDING_MODEL", "")

	cfg := EmbeddingConfigFromEnv()

	if cfg.APIKey != "ark-key" {
		t.Fatalf("expected ARK_API_KEY to win, got %s", cfg.APIKey)
	}
	if cfg.Model != defaultArkEmbeddingModel {
		t.Fatalf("unexpected default model: %s", cfg.Model)
	}
	if cfg.EndpointURL != defaultArkEmbeddingEndpoint {
		t.Fatalf("unexpected default endpoint: %s", cfg.EndpointURL)
	}
}
