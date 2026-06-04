package handler

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go-interview-agent/internal/knowledge"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

func TestUploadSavesAndIndexesMarkdown(t *testing.T) {
	gin.SetMode(gin.TestMode)
	retriever := knowledge.NewSimpleRetriever(nil)
	router := gin.New()
	router.POST("/upload", NewUploadHandler(t.TempDir(), retriever).Upload)

	resp := performUpload(t, router, "redis.md", "# Redis\n\nRedis 主从复制。")

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"chunks":1`) {
		t.Fatalf("expected chunks count, got %s", resp.Body.String())
	}
	if len(retriever.Documents()) != 1 {
		t.Fatalf("expected retriever to contain 1 doc, got %d", len(retriever.Documents()))
	}
}

func TestUploadReplacesExistingFileDocs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	retriever := knowledge.NewSimpleRetriever(nil)
	router := gin.New()
	router.POST("/upload", NewUploadHandler(t.TempDir(), retriever).Upload)

	first := performUpload(t, router, "redis.md", "# Redis\n\n旧内容。")
	if first.Code != http.StatusOK {
		t.Fatalf("expected first upload status 200, got %d", first.Code)
	}
	second := performUpload(t, router, "redis.md", "# Redis\n\n新内容。")
	if second.Code != http.StatusOK {
		t.Fatalf("expected second upload status 200, got %d", second.Code)
	}

	docs := retriever.Documents()
	if len(docs) != 1 {
		t.Fatalf("expected retriever to contain 1 replacement doc, got %d", len(docs))
	}
	if !strings.Contains(docs[0].Content, "新内容") {
		t.Fatalf("expected new content after replacement, got %s", docs[0].Content)
	}
}

func TestUploadRejectsUnsupportedFile(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/upload", NewUploadHandler(t.TempDir(), knowledge.NewSimpleRetriever(nil)).Upload)

	resp := performUpload(t, router, "notes.pdf", "ignored")

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.Code)
	}
}

func TestUploadRequiresFileField(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/upload", NewUploadHandler(t.TempDir(), knowledge.NewSimpleRetriever(nil)).Upload)

	req := httptest.NewRequest(http.MethodPost, "/upload", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.Code)
	}
}

func TestUploadReturnsServerErrorWithoutIndexer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/upload", NewUploadHandler(t.TempDir(), nil).Upload)

	resp := performUpload(t, router, "redis.md", "Redis 主从复制。")

	if resp.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", resp.Code)
	}
}

func TestUploadRejectsEmptyReadableContent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/upload", NewUploadHandler(t.TempDir(), knowledge.NewSimpleRetriever(nil)).Upload)

	resp := performUpload(t, router, "empty.md", "   \n\n  ")

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.Code)
	}
	if !strings.Contains(resp.Body.String(), "no readable content") {
		t.Fatalf("unexpected response: %s", resp.Body.String())
	}
}

func TestUploadReturnsServerErrorWhenSaveFails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	uploadDir := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(uploadDir, []byte("file"), 0o600); err != nil {
		t.Fatalf("write upload dir placeholder: %v", err)
	}
	router.POST("/upload", NewUploadHandler(uploadDir, knowledge.NewSimpleRetriever(nil)).Upload)

	resp := performUpload(t, router, "redis.md", "Redis 主从复制。")

	if resp.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", resp.Code)
	}
	if !strings.Contains(resp.Body.String(), "save uploaded file") {
		t.Fatalf("unexpected response: %s", resp.Body.String())
	}
}

func TestUploadReturnsServerErrorWhenIndexingFails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/upload", NewUploadHandler(t.TempDir(), &failingIndexer{err: errors.New("embed failed")}).Upload)

	resp := performUpload(t, router, "redis.md", "# Redis\n\nRedis 主从复制。")

	if resp.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", resp.Code)
	}
	if !strings.Contains(resp.Body.String(), "index uploaded file") {
		t.Fatalf("expected indexing error, got %s", resp.Body.String())
	}
}

func performUpload(t *testing.T, router *gin.Engine, filename string, content string) *httptest.ResponseRecorder {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filepath.Base(filename))
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	return resp
}

type failingIndexer struct {
	err error
}

func (i *failingIndexer) ReplaceDocumentsBySource(context.Context, string, []*schema.Document) error {
	return i.err
}
