package llm

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	chatopenai "github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/embedding"
)

const (
	defaultArkEmbeddingEndpoint = "https://ark.cn-beijing.volces.com/api/v3/embeddings/multimodal"
	defaultArkEmbeddingModel    = "ep-20260604165617-hwrkb"
)

// Config contains the OpenAI-compatible ChatModel settings used by Eino.
type Config struct {
	APIKey  string
	Model   string
	BaseURL string
	Timeout time.Duration
}

// EmbeddingConfig contains the Ark multimodal embedding settings used by Eino.
type EmbeddingConfig struct {
	APIKey      string
	Model       string
	EndpointURL string
	Timeout     time.Duration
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

// EmbeddingConfigFromEnv reads embedding settings from environment variables.
func EmbeddingConfigFromEnv() EmbeddingConfig {
	return EmbeddingConfig{
		APIKey:      firstNonEmpty(os.Getenv("ARK_API_KEY"), os.Getenv("APR_API_KEY")),
		Model:       firstNonEmpty(os.Getenv("ARK_EMBEDDING_MODEL"), os.Getenv("OPENAI_EMBEDDING_MODEL"), defaultArkEmbeddingModel),
		EndpointURL: firstNonEmpty(os.Getenv("ARK_EMBEDDING_URL"), defaultArkEmbeddingEndpoint),
		Timeout:     60 * time.Second,
	}
}

// NewChatModel creates an Eino OpenAI-compatible ChatModel.
func NewChatModel(ctx context.Context, cfg Config) (*chatopenai.ChatModel, error) {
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

	return chatopenai.NewChatModel(ctx, &chatopenai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
		Timeout: cfg.Timeout,
	})
}

// NewEmbedding creates an Eino Embedder backed by Ark multimodal embeddings.
func NewEmbedding(ctx context.Context, cfg EmbeddingConfig) (embedding.Embedder, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.Model = firstNonEmpty(cfg.Model, defaultArkEmbeddingModel)
	cfg.EndpointURL = firstNonEmpty(cfg.EndpointURL, defaultArkEmbeddingEndpoint)

	if cfg.APIKey == "" {
		return nil, fmt.Errorf("missing ARK_API_KEY or APR_API_KEY; run: export ARK_API_KEY=\"your Ark API key\"")
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 60 * time.Second
	}

	return NewArkEmbeddingClient(ArkEmbeddingConfig{
		APIKey:      cfg.APIKey,
		Model:       cfg.Model,
		EndpointURL: cfg.EndpointURL,
		Timeout:     cfg.Timeout,
	})
}

// NewChatModelFromEnv creates a ChatModel from OPENAI_* environment variables.
func NewChatModelFromEnv(ctx context.Context) (*chatopenai.ChatModel, error) {
	return NewChatModel(ctx, ConfigFromEnv())
}

// NewEmbeddingFromEnv creates an Embedder from OPENAI_* environment variables.
func NewEmbeddingFromEnv(ctx context.Context) (embedding.Embedder, error) {
	return NewEmbedding(ctx, EmbeddingConfigFromEnv())
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
