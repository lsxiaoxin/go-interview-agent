package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/schema"
)

func main() {
	apiKey := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	modelName := strings.TrimSpace(os.Getenv("OPENAI_MODEL"))
	baseURL := strings.TrimSpace(os.Getenv("OPENAI_BASE_URL"))

	if apiKey == "" {
		log.Fatal("missing OPENAI_API_KEY")
	}
	if modelName == "" {
		log.Fatal("missing OPENAI_MODEL")
	}

	question := strings.TrimSpace(strings.Join(os.Args[1:], " "))
	if question == "" {
		question = "请用一句话解释 Redis 主从复制。"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  apiKey,
		Model:   modelName,
		BaseURL: baseURL,
		Timeout: 60 * time.Second,
	})
	if err != nil {
		log.Fatalf("NewChatModel failed: %v", err)
	}

	resp, err := chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你是一个 Go 后端面试教练。回答要简洁、准确。"),
		schema.UserMessage(question),
	})
	if err != nil {
		log.Fatalf("Generate failed: %v", err)
	}

	fmt.Println(resp.Content)
}
