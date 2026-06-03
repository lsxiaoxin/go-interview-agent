package main

import (
	"bytes"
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
