package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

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
