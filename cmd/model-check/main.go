package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"go-interview-agent/internal/llm"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

var (
	newChatModelFromEnv = func(ctx context.Context) (model.BaseChatModel, error) {
		return llm.NewChatModelFromEnv(ctx)
	}
	newEmbeddingFromEnv = llm.NewEmbeddingFromEnv
)

func main() {
	log.SetFlags(0)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	question := strings.TrimSpace(strings.Join(args, " "))
	if question == "" {
		question = "请用一句话解释 Redis 主从复制。"
	}

	chatModel, err := newChatModelFromEnv(ctx)
	if err != nil {
		return err
	}
	embedder, err := newEmbeddingFromEnv(ctx)
	if err != nil {
		return err
	}

	embeddings, err := embedder.EmbedStrings(ctx, []string{question})
	if err != nil {
		return fmt.Errorf("embedding failed: %w", err)
	}
	if len(embeddings) != 1 || len(embeddings[0]) == 0 {
		return fmt.Errorf("embedding failed: empty vector")
	}

	resp, err := chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你是一个 Go 后端面试教练。回答要简洁、准确。"),
		schema.UserMessage(question),
	})
	if err != nil {
		return fmt.Errorf("generate failed: %w", err)
	}

	fmt.Fprintf(out, "embedding ok: dimensions=%d\n", len(embeddings[0]))
	fmt.Fprintln(out, resp.Content)
	return nil
}
