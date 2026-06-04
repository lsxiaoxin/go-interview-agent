package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-interview-agent/internal/rag"

	"github.com/gin-gonic/gin"
)

func TestNewRouterRegistersRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(Config{
		RAGService: &fakeRAGService{
			result: &rag.Result{Answer: "ok"},
		},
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
}

type fakeRAGService struct {
	result *rag.Result
}

func (s *fakeRAGService) Ask(context.Context, string) (*rag.Result, error) {
	return s.result, nil
}
