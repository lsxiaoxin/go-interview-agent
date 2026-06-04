package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"go-interview-agent/internal/document"
	"go-interview-agent/internal/knowledge"
	"go-interview-agent/internal/llm"
	"go-interview-agent/internal/rag"
	"go-interview-agent/internal/server"
)

const (
	defaultAddr    = ":8080"
	defaultDataDir = "data/uploads"
	defaultTopK    = 3
)

func main() {
	log.SetFlags(0)

	addr := flag.String("addr", defaultAddr, "HTTP listen address")
	dataDir := flag.String("data", defaultDataDir, "directory containing Markdown/TXT interview notes")
	topK := flag.Int("top-k", defaultTopK, "number of retrieved chunks used for each answer")
	flag.Parse()

	if err := run(context.Background(), *addr, *dataDir, *topK); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, addr string, dataDir string, topK int) error {
	addr = strings.TrimSpace(addr)
	dataDir = strings.TrimSpace(dataDir)

	if addr == "" {
		return fmt.Errorf("server address is required; use -addr to choose a listen address (default: %s)", defaultAddr)
	}
	if topK <= 0 {
		return fmt.Errorf("invalid -top-k %d: value must be greater than 0", topK)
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

	chatModel, err := llm.NewChatModelFromEnv(ctx)
	if err != nil {
		return err
	}
	embedder, err := llm.NewEmbeddingFromEnv(ctx)
	if err != nil {
		return err
	}

	retriever, err := knowledge.NewVectorRetriever(ctx, docs, embedder)
	if err != nil {
		return fmt.Errorf("build vector retriever: %w", err)
	}
	ragService, err := rag.NewService(rag.Config{
		Retriever: retriever,
		Model:     chatModel,
		TopK:      topK,
	})
	if err != nil {
		return err
	}

	router := server.NewRouter(server.Config{
		RAGService: ragService,
		Indexer:    retriever,
		UploadDir:  dataDir,
	})

	log.Printf("loaded %d chunks from %s", len(docs), dataDir)
	log.Printf("listening on %s", addr)
	return router.Run(addr)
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
