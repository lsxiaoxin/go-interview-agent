package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"go-interview-agent/internal/document"
	"go-interview-agent/internal/knowledge"
	"go-interview-agent/internal/llm"
	"go-interview-agent/internal/rag"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

var (
	newChatModelFromEnv = func(ctx context.Context) (model.BaseChatModel, error) {
		return llm.NewChatModelFromEnv(ctx)
	}
	newEmbeddingFromEnv  = llm.NewEmbeddingFromEnv
	newVectorRetrieverFn = knowledge.NewVectorRetriever
)

const (
	defaultDataDir = "data/uploads"
	defaultTopK    = 3
	askTimeout     = 120 * time.Second
)

func main() {
	log.SetFlags(0)

	dataDir := flag.String("data", defaultDataDir, "directory containing Markdown/TXT interview notes")
	topK := flag.Int("top-k", defaultTopK, "number of retrieved chunks used for each answer")
	flag.Parse()

	if err := run(context.Background(), os.Stdin, os.Stdout, *dataDir, *topK); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, in io.Reader, out io.Writer, dataDir string, topK int) error {
	dataDir = strings.TrimSpace(dataDir)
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

	chatModel, err := newChatModelFromEnv(ctx)
	if err != nil {
		return err
	}
	embedder, err := newEmbeddingFromEnv(ctx)
	if err != nil {
		return err
	}

	r, err := newVectorRetrieverFn(ctx, docs, embedder)
	if err != nil {
		return fmt.Errorf("build vector retriever: %w", err)
	}
	ragService, err := rag.NewService(rag.Config{
		Retriever: r,
		Model:     chatModel,
		TopK:      topK,
	})
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "Loaded %d chunks from %s\n", len(docs), dataDir)
	fmt.Fprintln(out, "Type an interview question. Type exit or quit to stop.")

	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 1024), 1024*1024)

	for {
		fmt.Fprint(out, "\n请输入面试问题：")
		if !scanner.Scan() {
			break
		}

		question := strings.TrimSpace(scanner.Text())
		if question == "" {
			continue
		}
		if shouldExit(question) {
			fmt.Fprintln(out, "Bye.")
			return nil
		}

		requestCtx, cancel := context.WithTimeout(ctx, askTimeout)
		result, err := ragService.Ask(requestCtx, question)
		cancel()
		if err != nil {
			fmt.Fprintf(out, "Error: %v\n", err)
			continue
		}

		fmt.Fprintln(out, "\nAI 回答：")
		fmt.Fprintln(out, result.Answer)
		printSources(out, result.Sources)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read question: %w", err)
	}

	return nil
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

func shouldExit(input string) bool {
	switch strings.ToLower(strings.TrimSpace(input)) {
	case "exit", "quit", ":q":
		return true
	default:
		return false
	}
}

func printSources(out io.Writer, sources []*schema.Document) {
	if len(sources) == 0 {
		fmt.Fprintln(out, "\nSources: none")
		return
	}

	fmt.Fprintln(out, "\nSources:")
	for i, source := range sources {
		if source == nil {
			continue
		}

		sourcePath, _ := source.MetaData["source"].(string)
		if sourcePath == "" {
			sourcePath = "unknown"
		}

		fmt.Fprintf(out, "%d. %s score=%.3f id=%s\n", i+1, sourcePath, source.Score(), source.ID)
	}
}
