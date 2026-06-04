package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestArkEmbeddingClientEmbedsEachText(t *testing.T) {
	var requests []arkEmbeddingRequest
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatalf("unexpected Authorization header: %s", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("unexpected Content-Type header: %s", r.Header.Get("Content-Type"))
		}

		var req arkEmbeddingRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		requests = append(requests, req)

		return jsonResponse(http.StatusOK, `{"data":[{"embedding":[0.1,0.2,0.3],"index":0}]}`), nil
	})}

	client, err := NewArkEmbeddingClient(ArkEmbeddingConfig{
		APIKey:      "test-key",
		Model:       "ep-test",
		EndpointURL: "https://ark.test/api/v3/embeddings/multimodal",
		HTTPClient:  httpClient,
	})
	if err != nil {
		t.Fatalf("NewArkEmbeddingClient returned error: %v", err)
	}

	got, err := client.EmbedStrings(context.Background(), []string{"天很蓝", "海很深"})
	if err != nil {
		t.Fatalf("EmbedStrings returned error: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 embeddings, got %d", len(got))
	}
	if len(got[0]) != 3 || got[0][0] != 0.1 || got[0][2] != 0.3 {
		t.Fatalf("unexpected embedding: %#v", got[0])
	}
	if len(requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(requests))
	}
	if requests[0].Model != "ep-test" {
		t.Fatalf("unexpected model: %s", requests[0].Model)
	}
	if len(requests[0].Input) != 1 || requests[0].Input[0].Type != "text" || requests[0].Input[0].Text != "天很蓝" {
		t.Fatalf("unexpected first input: %#v", requests[0].Input)
	}
	if requests[1].Input[0].Text != "海很深" {
		t.Fatalf("unexpected second input: %#v", requests[1].Input)
	}
}

func TestArkEmbeddingClientSupportsTopLevelEmbeddingResponse(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, `{"embedding":[1,2,3]}`), nil
	})}

	client, err := NewArkEmbeddingClient(ArkEmbeddingConfig{
		APIKey:      "test-key",
		EndpointURL: "https://ark.test/api/v3/embeddings/multimodal",
		HTTPClient:  httpClient,
	})
	if err != nil {
		t.Fatalf("NewArkEmbeddingClient returned error: %v", err)
	}

	got, err := client.EmbedStrings(context.Background(), []string{"text"})
	if err != nil {
		t.Fatalf("EmbedStrings returned error: %v", err)
	}
	if len(got) != 1 || len(got[0]) != 3 {
		t.Fatalf("unexpected embeddings: %#v", got)
	}
}

func TestArkEmbeddingClientSupportsObjectDataResponse(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, `{"data":{"embedding":[4,5,6],"index":0},"usage":{"prompt_tokens":3,"details":{"text_tokens":3}}}`), nil
	})}

	client, err := NewArkEmbeddingClient(ArkEmbeddingConfig{
		APIKey:      "test-key",
		EndpointURL: "https://ark.test/api/v3/embeddings/multimodal",
		HTTPClient:  httpClient,
	})
	if err != nil {
		t.Fatalf("NewArkEmbeddingClient returned error: %v", err)
	}

	got, err := client.EmbedStrings(context.Background(), []string{"text"})
	if err != nil {
		t.Fatalf("EmbedStrings returned error: %v", err)
	}
	if len(got) != 1 || len(got[0]) != 3 || got[0][0] != 4 {
		t.Fatalf("unexpected embeddings: %#v", got)
	}
}

func TestArkEmbeddingClientReportsHTTPError(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusUnauthorized, `{"error":{"code":"Unauthorized","message":"bad key"}}`), nil
	})}

	client, err := NewArkEmbeddingClient(ArkEmbeddingConfig{
		APIKey:      "test-key",
		EndpointURL: "https://ark.test/api/v3/embeddings/multimodal",
		HTTPClient:  httpClient,
	})
	if err != nil {
		t.Fatalf("NewArkEmbeddingClient returned error: %v", err)
	}

	_, err = client.EmbedStrings(context.Background(), []string{"text"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "Unauthorized") || !strings.Contains(err.Error(), "bad key") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestArkEmbeddingClientReportsTransportAndDecodeErrors(t *testing.T) {
	client, err := NewArkEmbeddingClient(ArkEmbeddingConfig{
		APIKey:      "test-key",
		EndpointURL: "https://ark.test/api/v3/embeddings/multimodal",
		HTTPClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, io.ErrUnexpectedEOF
		})},
	})
	if err != nil {
		t.Fatalf("NewArkEmbeddingClient returned error: %v", err)
	}
	if _, err := client.EmbedStrings(context.Background(), []string{"text"}); err == nil {
		t.Fatal("expected transport error")
	}

	client.httpClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, `{bad json`), nil
	})}
	if _, err := client.EmbedStrings(context.Background(), []string{"text"}); err == nil {
		t.Fatal("expected decode error")
	}
}

func TestArkEmbeddingClientHandlesEmptyInputAndCanceledContext(t *testing.T) {
	client, err := NewArkEmbeddingClient(ArkEmbeddingConfig{
		APIKey:      "test-key",
		EndpointURL: "https://ark.test/api/v3/embeddings/multimodal",
	})
	if err != nil {
		t.Fatalf("NewArkEmbeddingClient returned error: %v", err)
	}

	got, err := client.EmbedStrings(context.Background(), nil)
	if err != nil {
		t.Fatalf("empty input returned error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty embeddings, got %#v", got)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.EmbedStrings(ctx, []string{"text"}); err == nil {
		t.Fatal("expected canceled context error")
	}
}

func TestArkEmbeddingClientReportsAPIErrorPayload(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, `{"error":{"code":"BadRequest","type":"invalid","message":"bad input"}}`), nil
	})}
	client, err := NewArkEmbeddingClient(ArkEmbeddingConfig{
		APIKey:      "test-key",
		EndpointURL: "https://ark.test/api/v3/embeddings/multimodal",
		HTTPClient:  httpClient,
	})
	if err != nil {
		t.Fatalf("NewArkEmbeddingClient returned error: %v", err)
	}

	_, err = client.EmbedStrings(context.Background(), []string{"text"})
	if err == nil || !strings.Contains(err.Error(), "BadRequest") || !strings.Contains(err.Error(), "bad input") {
		t.Fatalf("unexpected API error: %v", err)
	}
}

func TestArkErrorMessageFallbacks(t *testing.T) {
	if got := arkErrorMessage([]byte(`{"code":"Bad","message":"bad input"}`)); got != "Bad: bad input" {
		t.Fatalf("unexpected coded message: %s", got)
	}
	if got := arkErrorMessage([]byte("  plain error  ")); got != "plain error" {
		t.Fatalf("unexpected plain message: %s", got)
	}
	if got := arkErrorMessage([]byte("  ")); got != "empty response body" {
		t.Fatalf("unexpected empty message: %s", got)
	}
	if got := formatArkError(&arkEmbeddingError{}); got != "unknown error" {
		t.Fatalf("unexpected empty formatted error: %s", got)
	}
}

func TestArkEmbeddingClientReportsMissingEmbedding(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, `{"data":[{"index":0}]}`), nil
	})}

	client, err := NewArkEmbeddingClient(ArkEmbeddingConfig{
		APIKey:      "test-key",
		EndpointURL: "https://ark.test/api/v3/embeddings/multimodal",
		HTTPClient:  httpClient,
	})
	if err != nil {
		t.Fatalf("NewArkEmbeddingClient returned error: %v", err)
	}

	_, err = client.EmbedStrings(context.Background(), []string{"text"})
	if err == nil {
		t.Fatal("expected missing embedding error")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}
