package server

import (
	"go-interview-agent/internal/handler"

	"github.com/gin-gonic/gin"
)

type Config struct {
	RAGService handler.RAGService
}

func NewRouter(cfg Config) *gin.Engine {
	router := gin.Default()

	router.GET("/health", handler.Health)
	router.POST("/ask", handler.NewAskHandler(cfg.RAGService).Ask)

	return router
}
