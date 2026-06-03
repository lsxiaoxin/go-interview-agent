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

	"github.com/cloudwego/eino/schema"
)

const (
	defaultDataDir = "data/uploads"
	defaultTopK    = 3
	askTimeout     = 120 * time.Second
)

func main() {
	dataDir := flag.String("data", defaultDataDir, "directory containing Markdown/TXT interview notes")
	topK := flag.Int("top-k", defaultTopK, "number of retrieved chunks used for each answer")
	flag.Parse()

	if err := run(context.Background(), os.Stdin, os.Stdout, *dataDir, *topK); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, in io.Reader, out io.Writer, dataDir string, topK int) error {
	docs, err := document.LoadDir(dataDir)
	if err != nil {
		return fmt.Errorf("load notes from %s: %w", dataDir, err)
	}
	if len(docs) == 0 {
		return fmt.Errorf("no Markdown/TXT notes found in %s", dataDir)
	}

	chatModel, err := llm.NewChatModelFromEnv(ctx)
	if err != nil {
		return err
	}

	r := knowledge.NewSimpleRetriever(docs)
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

		fmt.Fprintf(out, "%d. %s score=%.0f id=%s\n", i+1, sourcePath, source.Score(), source.ID)
	}
}
