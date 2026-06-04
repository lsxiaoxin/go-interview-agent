package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"go-interview-agent/internal/agent"
	"go-interview-agent/internal/document"
	"go-interview-agent/internal/knowledge"
	"go-interview-agent/internal/llm"
	"go-interview-agent/internal/server"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

var (
	newChatModelFromEnv = func(ctx context.Context) (model.ToolCallingChatModel, error) {
		return llm.NewChatModelFromEnv(ctx)
	}
	newEmbeddingFromEnv = llm.NewEmbeddingFromEnv
	runHTTPServer       = func(router *gin.Engine, addr string) error {
		return router.Run(addr)
	}
)

const (
	defaultAddr          = ":8080"
	defaultDataDir       = "data/uploads"
	defaultTopK          = 3
	defaultRetrieverMode = "chroma"
	retrieverModeChroma  = "chroma"
	retrieverModeMemory  = "memory"
)

type retrieverIndexer interface {
	retriever.Retriever
	ReplaceDocumentsBySource(ctx context.Context, source string, docs []*schema.Document) error
}

func main() {
	log.SetFlags(0)

	addr := flag.String("addr", defaultAddr, "HTTP listen address")
	dataDir := flag.String("data", defaultDataDir, "directory containing Markdown/TXT interview notes")
	topK := flag.Int("top-k", defaultTopK, "number of retrieved chunks used for each answer")
	retrieverMode := flag.String("retriever", defaultRetrieverMode, "retriever backend: chroma or memory")
	flag.Parse()

	if err := run(context.Background(), *addr, *dataDir, *topK, *retrieverMode); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, addr string, dataDir string, topK int, retrieverMode string) error {
	addr = strings.TrimSpace(addr)
	dataDir = strings.TrimSpace(dataDir)
	retrieverMode = strings.ToLower(strings.TrimSpace(retrieverMode))

	if addr == "" {
		return fmt.Errorf("server address is required; use -addr to choose a listen address (default: %s)", defaultAddr)
	}
	if topK <= 0 {
		return fmt.Errorf("invalid -top-k %d: value must be greater than 0", topK)
	}
	if err := validateRetrieverMode(retrieverMode); err != nil {
		return err
	}
	if err := validateNotesDir(dataDir); err != nil {
		return err
	}

	docs, err := document.LoadDir(dataDir)
	if err != nil {
		return fmt.Errorf("failed to read notes directory %q; use -data to choose a Markdown/TXT notes directory (default: %s): %w", dataDir, defaultDataDir, err)
	}
	if len(docs) == 0 {
		return fmt.Errorf("no Markdown/TXT notes found in %q; put .md or .txt files in this directory, or use -data to choose another directory (default: %s)", dataDir, defaultDataDir)
	}

	chatModel, err := newChatModelFromEnv(ctx)
	if err != nil {
		return err
	}
	embedder, err := newEmbeddingFromEnv(ctx)
	if err != nil {
		return err
	}

	retriever, err := newRetriever(ctx, retrieverMode, docs, embedder)
	if err != nil {
		return err
	}
	agentService, err := agent.NewService(ctx, agent.Config{
		Model:     chatModel,
		Retriever: retriever,
		TopK:      topK,
	})
	if err != nil {
		return err
	}

	router := server.NewRouter(server.Config{
		RAGService: agentService,
		Indexer:    retriever,
		UploadDir:  dataDir,
	})

	log.Printf("loaded %d chunks from %s", len(docs), dataDir)
	log.Printf("retriever backend: %s", retrieverMode)
	log.Printf("agent tool: %s", agent.SearchInterviewNotesToolName)
	log.Printf("listening on %s", addr)
	return runHTTPServer(router, addr)
}

func newRetriever(ctx context.Context, mode string, docs []*schema.Document, embedder embedding.Embedder) (retrieverIndexer, error) {
	switch mode {
	case retrieverModeChroma:
		r, err := knowledge.NewChromaRetriever(ctx, docs, embedder, knowledge.ChromaConfig{
			URL:        os.Getenv("CHROMA_URL"),
			Collection: os.Getenv("CHROMA_COLLECTION"),
		})
		if err != nil {
			return nil, fmt.Errorf("build Chroma retriever: %w", err)
		}
		return r, nil
	case retrieverModeMemory:
		r, err := knowledge.NewVectorRetriever(ctx, docs, embedder)
		if err != nil {
			return nil, fmt.Errorf("build in-memory vector retriever: %w", err)
		}
		return r, nil
	default:
		return nil, fmt.Errorf("invalid -retriever %q: value must be %q or %q", mode, retrieverModeChroma, retrieverModeMemory)
	}
}

func validateRetrieverMode(mode string) error {
	switch mode {
	case retrieverModeChroma, retrieverModeMemory:
		return nil
	default:
		return fmt.Errorf("invalid -retriever %q: value must be %q or %q", mode, retrieverModeChroma, retrieverModeMemory)
	}
}

func validateNotesDir(dataDir string) error {
	if dataDir == "" {
		return fmt.Errorf("notes directory is required; use -data to choose a Markdown/TXT notes directory (default: %s)", defaultDataDir)
	}

	info, err := os.Stat(dataDir)
	if err != nil {
		return fmt.Errorf("cannot access notes directory %q; use -data to choose a Markdown/TXT notes directory (default: %s): %w", dataDir, defaultDataDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("notes path %q is not a directory; use -data to choose a Markdown/TXT notes directory (default: %s)", dataDir, defaultDataDir)
	}

	return nil
}
