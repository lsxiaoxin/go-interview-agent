package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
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
