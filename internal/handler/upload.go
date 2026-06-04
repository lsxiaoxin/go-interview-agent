package handler

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"go-interview-agent/internal/document"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

type DocumentIndexer interface {
	ReplaceDocumentsBySource(ctx context.Context, source string, docs []*schema.Document) error
}

type UploadHandler struct {
	uploadDir string
	indexer   DocumentIndexer
}

type UploadResponse struct {
	Message  string `json:"message"`
	Filename string `json:"filename"`
	Chunks   int    `json:"chunks"`
}

func NewUploadHandler(uploadDir string, indexer DocumentIndexer) *UploadHandler {
	return &UploadHandler{
		uploadDir: uploadDir,
		indexer:   indexer,
	}
}

func (h *UploadHandler) Upload(c *gin.Context) {
	if h.indexer == nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "retriever is not configured",
		})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "file field is required",
		})
		return
	}

	filename := filepath.Base(file.Filename)
	if filename == "." || filename == string(filepath.Separator) || strings.TrimSpace(filename) == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid filename",
		})
		return
	}
	if !isSupportedUpload(filename) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "only .md and .txt files are supported",
		})
		return
	}

	path := filepath.Join(h.uploadDir, filename)
	if err := c.SaveUploadedFile(file, path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("save uploaded file: %v", err),
		})
		return
	}

	docs, err := document.LoadFile(path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("load uploaded file: %v", err),
		})
		return
	}
	if len(docs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "uploaded file has no readable content",
		})
		return
	}

	if err := h.indexer.ReplaceDocumentsBySource(c.Request.Context(), path, docs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("index uploaded file: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, UploadResponse{
		Message:  "upload success",
		Filename: filename,
		Chunks:   len(docs),
	})
}

func isSupportedUpload(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".md" || ext == ".txt"
}
