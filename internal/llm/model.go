package llm

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
)

// Config contains the OpenAI-compatible ChatModel settings used by Eino.
type Config struct {
	APIKey  string
	Model   string
	BaseURL string
	Timeout time.Duration
}

// ConfigFromEnv reads model settings from environment variables.
func ConfigFromEnv() Config {
	return Config{
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		Model:   os.Getenv("OPENAI_MODEL"),
		BaseURL: os.Getenv("OPENAI_BASE_URL"),
		Timeout: 60 * time.Second,
	}
}

// NewChatModel creates an Eino OpenAI-compatible ChatModel.
func NewChatModel(ctx context.Context, cfg Config) (*openai.ChatModel, error) {
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.Model = strings.TrimSpace(cfg.Model)
	cfg.BaseURL = strings.TrimSpace(cfg.BaseURL)

	if cfg.APIKey == "" {
		return nil, fmt.Errorf("missing OPENAI_API_KEY; run: export OPENAI_API_KEY=\"your API key\"")
	}
	if cfg.Model == "" {
		return nil, fmt.Errorf("missing OPENAI_MODEL; run: export OPENAI_MODEL=\"your model name\"")
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 60 * time.Second
	}

	return openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
		Timeout: cfg.Timeout,
	})
}

// NewChatModelFromEnv creates a ChatModel from OPENAI_* environment variables.
func NewChatModelFromEnv(ctx context.Context) (*openai.ChatModel, error) {
	return NewChatModel(ctx, ConfigFromEnv())
}
