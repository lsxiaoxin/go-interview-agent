package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"go-interview-agent/internal/llm"

	"github.com/cloudwego/eino/schema"
)

func main() {
	log.SetFlags(0)

	question := strings.TrimSpace(strings.Join(os.Args[1:], " "))
	if question == "" {
		question = "请用一句话解释 Redis 主从复制。"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	chatModel, err := llm.NewChatModelFromEnv(ctx)
	if err != nil {
		log.Fatal(err)
	}
	embedder, err := llm.NewEmbeddingFromEnv(ctx)
	if err != nil {
		log.Fatal(err)
	}

	embeddings, err := embedder.EmbedStrings(ctx, []string{question})
	if err != nil {
		log.Fatalf("Embedding failed: %v", err)
	}
	if len(embeddings) != 1 || len(embeddings[0]) == 0 {
		log.Fatal("Embedding failed: empty vector")
	}

	resp, err := chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你是一个 Go 后端面试教练。回答要简洁、准确。"),
		schema.UserMessage(question),
	})
	if err != nil {
		log.Fatalf("Generate failed: %v", err)
	}

	fmt.Printf("embedding ok: dimensions=%d\n", len(embeddings[0]))
	fmt.Println(resp.Content)
}
