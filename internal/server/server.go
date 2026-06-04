package server

import (
	"go-interview-agent/internal/handler"
	"go-interview-agent/internal/knowledge"

	"github.com/gin-gonic/gin"
)

type Config struct {
	RAGService handler.RAGService
	Retriever  *knowledge.SimpleRetriever
	UploadDir  string
}

func NewRouter(cfg Config) *gin.Engine {
	router := gin.Default()

	router.GET("/health", handler.Health)
	router.POST("/ask", handler.NewAskHandler(cfg.RAGService).Ask)
	router.POST("/upload", handler.NewUploadHandler(cfg.UploadDir, cfg.Retriever).Upload)

	return router
}
