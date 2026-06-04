package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/embedding"
)

// ArkEmbeddingConfig contains Volcengine Ark multimodal embedding settings.
type ArkEmbeddingConfig struct {
	APIKey      string
	Model       string
	EndpointURL string
	Timeout     time.Duration
	HTTPClient  *http.Client
}

// ArkEmbeddingClient implements Eino embedding.Embedder with Ark multimodal embeddings.
type ArkEmbeddingClient struct {
	apiKey      string
	model       string
	endpointURL string
	httpClient  *http.Client
}

type arkEmbeddingRequest struct {
	Model string              `json:"model"`
	Input []arkEmbeddingInput `json:"input"`
}

type arkEmbeddingInput struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

type arkEmbeddingResponse struct {
	Data      json.RawMessage    `json:"data"`
	Embedding []float64          `json:"embedding"`
	Error     *arkEmbeddingError `json:"error"`
	Message   string             `json:"message"`
	Code      string             `json:"code"`
	Usage     map[string]any     `json:"usage"`
	Extra     map[string]any     `json:"-"`
}

type arkEmbeddingData struct {
	Embedding []float64 `json:"embedding"`
	Index     int       `json:"index"`
}

type arkEmbeddingError struct {
	Message string `json:"message"`
	Code    string `json:"code"`
	Type    string `json:"type"`
}

// NewArkEmbeddingClient creates an Ark multimodal embedding client.
func NewArkEmbeddingClient(cfg ArkEmbeddingConfig) (*ArkEmbeddingClient, error) {
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.Model = firstNonEmpty(cfg.Model, defaultArkEmbeddingModel)
	cfg.EndpointURL = firstNonEmpty(cfg.EndpointURL, defaultArkEmbeddingEndpoint)
	if cfg.Timeout <= 0 {
		cfg.Timeout = 60 * time.Second
	}

	if cfg.APIKey == "" {
		return nil, fmt.Errorf("missing Ark API key")
	}
	if cfg.EndpointURL == "" {
		return nil, fmt.Errorf("missing Ark embedding endpoint URL")
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: cfg.Timeout}
	}

	return &ArkEmbeddingClient{
		apiKey:      cfg.APIKey,
		model:       cfg.Model,
		endpointURL: cfg.EndpointURL,
		httpClient:  httpClient,
	}, nil
}

// EmbedStrings embeds texts by calling Ark once per text.
func (c *ArkEmbeddingClient) EmbedStrings(ctx context.Context, texts []string, opts ...embedding.Option) ([][]float64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(texts) == 0 {
		return [][]float64{}, nil
	}

	options := &embedding.Options{Model: &c.model}
	options = embedding.GetCommonOptions(options, opts...)
	model := c.model
	if options.Model != nil {
		model = strings.TrimSpace(*options.Model)
	}
	if model == "" {
		model = defaultArkEmbeddingModel
	}

	embeddings := make([][]float64, 0, len(texts))
	for _, text := range texts {
		vector, err := c.embedText(ctx, model, text)
		if err != nil {
			return nil, err
		}
		embeddings = append(embeddings, vector)
	}
	return embeddings, nil
}

func (c *ArkEmbeddingClient) embedText(ctx context.Context, model string, text string) ([]float64, error) {
	reqBody := arkEmbeddingRequest{
		Model: model,
		Input: []arkEmbeddingInput{
			{
				Type: "text",
				Text: text,
			},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal Ark embedding request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpointURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create Ark embedding request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call Ark embedding API: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return nil, fmt.Errorf("read Ark embedding response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("Ark embedding API returned %d: %s", resp.StatusCode, arkErrorMessage(respBody))
	}

	var payload arkEmbeddingResponse
	if err := json.Unmarshal(respBody, &payload); err != nil {
		return nil, fmt.Errorf("decode Ark embedding response: %w", err)
	}
	if payload.Error != nil {
		return nil, fmt.Errorf("Ark embedding API error: %s", formatArkError(payload.Error))
	}

	vector := extractArkEmbedding(payload)
	if len(vector) == 0 {
		return nil, fmt.Errorf("Ark embedding response has no embedding")
	}
	return vector, nil
}

func extractArkEmbedding(payload arkEmbeddingResponse) []float64 {
	if len(payload.Data) > 0 {
		var dataList []arkEmbeddingData
		if err := json.Unmarshal(payload.Data, &dataList); err == nil {
			for _, item := range dataList {
				if len(item.Embedding) > 0 {
					return item.Embedding
				}
			}
		}

		var data arkEmbeddingData
		if err := json.Unmarshal(payload.Data, &data); err == nil && len(data.Embedding) > 0 {
			return data.Embedding
		}
	}
	return payload.Embedding
}

func arkErrorMessage(body []byte) string {
	var payload arkEmbeddingResponse
	if err := json.Unmarshal(body, &payload); err == nil {
		if payload.Error != nil {
			return formatArkError(payload.Error)
		}
		if strings.TrimSpace(payload.Message) != "" {
			if strings.TrimSpace(payload.Code) != "" {
				return payload.Code + ": " + payload.Message
			}
			return payload.Message
		}
	}

	message := strings.TrimSpace(string(body))
	if message == "" {
		return "empty response body"
	}
	return message
}

func formatArkError(err *arkEmbeddingError) string {
	if err == nil {
		return ""
	}
	parts := make([]string, 0, 3)
	if strings.TrimSpace(err.Code) != "" {
		parts = append(parts, err.Code)
	}
	if strings.TrimSpace(err.Type) != "" {
		parts = append(parts, err.Type)
	}
	if strings.TrimSpace(err.Message) != "" {
		parts = append(parts, err.Message)
	}
	if len(parts) == 0 {
		return "unknown error"
	}
	return strings.Join(parts, ": ")
}

var _ embedding.Embedder = (*ArkEmbeddingClient)(nil)
