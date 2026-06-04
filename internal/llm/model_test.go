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
