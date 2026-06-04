package handler

import (
	"context"
	"net/http"
	"strings"

	"go-interview-agent/internal/rag"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

type RAGService interface {
	Ask(ctx context.Context, question string) (*rag.Result, error)
}

type AskHandler struct {
	service RAGService
}

type AskRequest struct {
	Question string `json:"question"`
}

type AskResponse struct {
	Answer  string           `json:"answer"`
	Sources []SourceResponse `json:"sources"`
}

type SourceResponse struct {
	ID      string  `json:"id"`
	Source  string  `json:"source"`
	Score   float64 `json:"score"`
	Preview string  `json:"preview"`
}

func NewAskHandler(service RAGService) *AskHandler {
	return &AskHandler{service: service}
}

func (h *AskHandler) Ask(c *gin.Context) {
	var req AskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid JSON body",
		})
		return
	}

	question := strings.TrimSpace(req.Question)
	if question == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "question is required",
		})
		return
	}

	result, err := h.service.Ask(c.Request.Context(), question)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	if result == nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "empty RAG result",
		})
		return
	}

	c.JSON(http.StatusOK, AskResponse{
		Answer:  result.Answer,
		Sources: buildSourceResponses(result.Sources),
	})
}

func buildSourceResponses(docs []*schema.Document) []SourceResponse {
	sources := make([]SourceResponse, 0, len(docs))
	for _, doc := range docs {
		if doc == nil {
			continue
		}

		source, _ := doc.MetaData["source"].(string)
		if source == "" {
			source = "unknown"
		}

		sources = append(sources, SourceResponse{
			ID:      doc.ID,
			Source:  source,
			Score:   doc.Score(),
			Preview: preview(doc.Content, 80),
		})
	}

	return sources
}

func preview(content string, limit int) string {
	content = strings.TrimSpace(content)
	if limit <= 0 || content == "" {
		return ""
	}

	runes := []rune(content)
	if len(runes) <= limit {
		return content
	}

	return string(runes[:limit]) + "..."
}
