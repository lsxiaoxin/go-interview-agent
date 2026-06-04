package server

import (
	"net/http"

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
	router.Use(cors())

	router.GET("/health", handler.Health)
	router.POST("/ask", handler.NewAskHandler(cfg.RAGService).Ask)
	router.POST("/upload", handler.NewUploadHandler(cfg.UploadDir, cfg.Retriever).Upload)

	return router
}

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		headers := c.Writer.Header()
		headers.Set("Access-Control-Allow-Origin", "*")
		headers.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		headers.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		headers.Set("Access-Control-Max-Age", "86400")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
