package handler

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"go-interview-agent/internal/document"
	"go-interview-agent/internal/knowledge"

	"github.com/gin-gonic/gin"
)

type UploadHandler struct {
	uploadDir string
	retriever *knowledge.SimpleRetriever
}

type UploadResponse struct {
	Message  string `json:"message"`
	Filename string `json:"filename"`
	Chunks   int    `json:"chunks"`
}

func NewUploadHandler(uploadDir string, retriever *knowledge.SimpleRetriever) *UploadHandler {
	return &UploadHandler{
		uploadDir: uploadDir,
		retriever: retriever,
	}
}

func (h *UploadHandler) Upload(c *gin.Context) {
	if h.retriever == nil {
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

	h.retriever.ReplaceDocumentsBySource(path, docs)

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
