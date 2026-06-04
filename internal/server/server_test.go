package server

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"go-interview-agent/internal/knowledge"
	"go-interview-agent/internal/rag"

	"github.com/gin-gonic/gin"
)

func TestNewRouterRegistersRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	retriever := knowledge.NewSimpleRetriever(nil)
	router := NewRouter(Config{
		RAGService: &fakeRAGService{
			result: &rag.Result{Answer: "ok"},
		},
		Indexer:   retriever,
		UploadDir: t.TempDir(),
	})

	healthReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	healthResp := httptest.NewRecorder()
	router.ServeHTTP(healthResp, healthReq)
	if healthResp.Code != http.StatusOK {
		t.Fatalf("expected health status 200, got %d", healthResp.Code)
	}

	askReq := httptest.NewRequest(http.MethodPost, "/ask", strings.NewReader(`{"question":"Redis"}`))
	askReq.Header.Set("Content-Type", "application/json")
	askResp := httptest.NewRecorder()
	router.ServeHTTP(askResp, askReq)
	if askResp.Code != http.StatusOK {
		t.Fatalf("expected ask status 200, got %d", askResp.Code)
	}

	var uploadBody bytes.Buffer
	writer := multipart.NewWriter(&uploadBody)
	part, err := writer.CreateFormFile("file", filepath.Base("redis.md"))
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write([]byte("# Redis\n\nRedis 主从复制。")); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	uploadReq := httptest.NewRequest(http.MethodPost, "/upload", &uploadBody)
	uploadReq.Header.Set("Content-Type", writer.FormDataContentType())
	uploadResp := httptest.NewRecorder()
	router.ServeHTTP(uploadResp, uploadReq)
	if uploadResp.Code != http.StatusOK {
		t.Fatalf("expected upload status 200, got %d", uploadResp.Code)
	}
	if len(retriever.Documents()) != 1 {
		t.Fatalf("expected uploaded doc to be indexed, got %d docs", len(retriever.Documents()))
	}
}

func TestNewRouterHandlesCorsPreflight(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(Config{
		RAGService: &fakeRAGService{
			result: &rag.Result{Answer: "ok"},
		},
		Indexer:   knowledge.NewSimpleRetriever(nil),
		UploadDir: t.TempDir(),
	})

	req := httptest.NewRequest(http.MethodOptions, "/ask", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", resp.Code)
	}
	if resp.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("expected CORS allow origin header, got %q", resp.Header().Get("Access-Control-Allow-Origin"))
	}
	if resp.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Fatal("expected CORS allow methods header")
	}
}

type fakeRAGService struct {
	result *rag.Result
}

func (s *fakeRAGService) Ask(context.Context, string) (*rag.Result, error) {
	return s.result, nil
}
