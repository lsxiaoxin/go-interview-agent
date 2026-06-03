package document

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMarkdownFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "redis.md")
	content := "# Redis 主从复制\n\nRedis 主从复制分为全量同步和增量同步。\n\n从库第一次连接主库时，会发送同步请求。"

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}

	docs, err := LoadMarkdownFile(path)
	if err != nil {
		t.Fatalf("LoadMarkdownFile returned error: %v", err)
	}
	if len(docs) != 1 {
		t.Fatalf("expected 1 merged chunk, got %d", len(docs))
	}
	if docs[0].ID != path+"#chunk-1" {
		t.Fatalf("unexpected doc id: %s", docs[0].ID)
	}
	if docs[0].MetaData["source"] != path {
		t.Fatalf("unexpected source metadata: %v", docs[0].MetaData["source"])
	}
	if !strings.Contains(docs[0].Content, "Redis 主从复制分为全量同步和增量同步") {
		t.Fatalf("missing expected content: %s", docs[0].Content)
	}
}

func TestLoadFileRejectsUnsupportedType(t *testing.T) {
	_, err := LoadFile("notes.pdf")
	if err == nil {
		t.Fatal("expected unsupported file type error")
	}
}

func TestLoadDirLoadsMarkdownAndTextFiles(t *testing.T) {
	dir := t.TempDir()
	mdPath := filepath.Join(dir, "redis.md")
	txtPath := filepath.Join(dir, "mysql.txt")
	pdfPath := filepath.Join(dir, "ignore.pdf")

	if err := os.WriteFile(mdPath, []byte("Redis 主从复制\n\n全量同步和增量同步。"), 0o600); err != nil {
		t.Fatalf("write markdown file: %v", err)
	}
	if err := os.WriteFile(txtPath, []byte("MySQL 索引\n\nB+ 树适合范围查询。"), 0o600); err != nil {
		t.Fatalf("write text file: %v", err)
	}
	if err := os.WriteFile(pdfPath, []byte("ignored"), 0o600); err != nil {
		t.Fatalf("write ignored file: %v", err)
	}

	docs, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir returned error: %v", err)
	}
	if len(docs) != 2 {
		t.Fatalf("expected 2 documents, got %d", len(docs))
	}

	sources := map[any]bool{
		docs[0].MetaData["source"]: true,
		docs[1].MetaData["source"]: true,
	}
	if !sources[mdPath] || !sources[txtPath] {
		t.Fatalf("unexpected sources: %v", sources)
	}
}
