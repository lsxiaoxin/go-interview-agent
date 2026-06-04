package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-interview-agent/internal/rag"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

func TestAskReturnsAnswerAndSources(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &fakeRAGService{
		result: &rag.Result{
			Answer: "Redis 主从复制包含全量同步和增量同步。",
			Sources: []*schema.Document{
				(&schema.Document{
					ID:      "data/uploads/redis.md#chunk-1",
					Content: strings.Repeat("Redis 主从复制", 20),
					MetaData: map[string]any{
						"source": "data/uploads/redis.md",
					},
				}).WithScore(3),
			},
		},
	}
	router := gin.New()
	router.POST("/ask", NewAskHandler(service).Ask)

	req := httptest.NewRequest(http.MethodPost, "/ask", strings.NewReader(`{"question":"Redis 主从复制怎么回答？"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if service.question != "Redis 主从复制怎么回答？" {
		t.Fatalf("unexpected question: %s", service.question)
	}

	var body AskResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Answer == "" {
		t.Fatal("expected answer")
	}
	if len(body.Sources) != 1 {
		t.Fatalf("expected 1 source, got %d", len(body.Sources))
	}
	if body.Sources[0].Source != "data/uploads/redis.md" {
		t.Fatalf("unexpected source: %s", body.Sources[0].Source)
	}
	if body.Sources[0].Score != 3 {
		t.Fatalf("unexpected score: %v", body.Sources[0].Score)
	}
	if len([]rune(body.Sources[0].Preview)) > 83 {
		t.Fatalf("preview was not shortened: %s", body.Sources[0].Preview)
	}
}

func TestAskRejectsBlankQuestion(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/ask", NewAskHandler(&fakeRAGService{}).Ask)

	req := httptest.NewRequest(http.MethodPost, "/ask", strings.NewReader(`{"question":" "}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.Code)
	}
}

func TestAskRejectsInvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/ask", NewAskHandler(&fakeRAGService{}).Ask)

	req := httptest.NewRequest(http.MethodPost, "/ask", strings.NewReader(`{"question":`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.Code)
	}
}

func TestAskReturnsServerError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/ask", NewAskHandler(&fakeRAGService{err: errors.New("model failed")}).Ask)

	req := httptest.NewRequest(http.MethodPost, "/ask", strings.NewReader(`{"question":"Redis"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", resp.Code)
	}
}

func TestAskReturnsServerErrorForEmptyResult(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/ask", NewAskHandler(&fakeRAGService{}).Ask)

	req := httptest.NewRequest(http.MethodPost, "/ask", strings.NewReader(`{"question":"Redis"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", resp.Code)
	}
}

func TestSourceResponseDefaultsAndPreview(t *testing.T) {
	sources := buildSourceResponses([]*schema.Document{
		nil,
		{ID: "doc", Content: "短内容"},
	})
	if len(sources) != 1 {
		t.Fatalf("expected one source, got %d", len(sources))
	}
	if sources[0].Source != "unknown" || sources[0].Preview != "短内容" {
		t.Fatalf("unexpected source response: %#v", sources[0])
	}
	if preview("content", 0) != "" {
		t.Fatal("non-positive preview limit should return empty string")
	}
	if preview(" ", 10) != "" {
		t.Fatal("blank preview content should return empty string")
	}
}

type fakeRAGService struct {
	result   *rag.Result
	err      error
	question string
}

func (s *fakeRAGService) Ask(_ context.Context, question string) (*rag.Result, error) {
	s.question = question
	return s.result, s.err
}
