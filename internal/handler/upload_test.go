package handler

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"go-interview-agent/internal/knowledge"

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
