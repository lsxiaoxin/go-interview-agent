package document

import (
	"strings"
	"testing"
)

func TestSplitByParagraphMergesShortParagraphs(t *testing.T) {
	content := "第一段\n\n第二段\n\n第三段"

	chunks := splitByParagraph(content)
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	if chunks[0] != "第一段\n\n第二段\n\n第三段" {
		t.Fatalf("unexpected chunk content: %q", chunks[0])
	}
}

func TestSplitByParagraphUsesMarkdownHeadingsAsBoundaries(t *testing.T) {
	content := "# Redis 主从复制\n\n全量同步和增量同步。\n\n# Redis 哨兵机制\n\nSentinel 会监控 master。"

	chunks := splitByParagraph(content)
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	if !strings.Contains(chunks[0], "Redis 主从复制") {
		t.Fatalf("first chunk should contain replication topic: %q", chunks[0])
	}
	if !strings.Contains(chunks[1], "Redis 哨兵机制") {
		t.Fatalf("second chunk should contain sentinel topic: %q", chunks[1])
	}
}

func TestSplitByParagraphKeepsChunksUnderMaxSize(t *testing.T) {
	longParagraph := strings.Repeat("数", maxChunkRunes+20)

	chunks := splitByParagraph(longParagraph)
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	for _, chunk := range chunks {
		if runeLen(chunk) > maxChunkRunes {
			t.Fatalf("chunk is too long: %d", runeLen(chunk))
		}
	}
}
