package agent

import (
	"context"
	"errors"
	"strings"
	"testing"

	modelcomponent "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

func TestAskRunsSearchToolAndGeneratesFinalAnswer(t *testing.T) {
	docs := []*schema.Document{
		(&schema.Document{
			ID:      "redis-1",
			Content: "Redis 主从复制包含全量同步和增量同步。",
			MetaData: map[string]any{
				"source": "data/uploads/redis.md",
			},
		}).WithScore(0.92),
	}
	r := &fakeRetriever{docs: docs}
	m := &fakeToolCallingModel{
		responses: []*schema.Message{
			schema.AssistantMessage("", []schema.ToolCall{
				{
					ID:   "call-1",
					Type: "function",
					Function: schema.FunctionCall{
						Name:      SearchInterviewNotesToolName,
						Arguments: `{"query":"Redis 主从复制怎么回答？"}`,
					},
				},
			}),
			schema.AssistantMessage("面试版回答：Redis 主从复制包含全量同步和增量同步。", nil),
		},
	}

	svc, err := NewService(context.Background(), Config{
		Model:     m,
		Retriever: r,
		TopK:      2,
	})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}

	got, err := svc.Ask(context.Background(), "Redis 主从复制怎么回答？")
	if err != nil {
		t.Fatalf("Ask returned error: %v", err)
	}

	if got.Answer != "面试版回答：Redis 主从复制包含全量同步和增量同步。" {
		t.Fatalf("unexpected answer: %s", got.Answer)
	}
	if len(got.Sources) != 1 || got.Sources[0].ID != "redis-1" {
		t.Fatalf("unexpected sources: %#v", got.Sources)
	}
	if r.query != "Redis 主从复制怎么回答？" {
		t.Fatalf("unexpected retriever query: %s", r.query)
	}
	if r.topK != 2 {
		t.Fatalf("expected topK 2, got %d", r.topK)
	}
	if len(m.boundTools) != 1 || m.boundTools[0].Name != SearchInterviewNotesToolName {
		t.Fatalf("search tool was not bound: %#v", m.boundTools)
	}
	if len(m.calls) != 2 {
		t.Fatalf("expected 2 model calls, got %d", len(m.calls))
	}

	finalMessages := m.calls[1]
	if len(finalMessages) != 4 {
		t.Fatalf("expected system, user, assistant tool call, tool result messages; got %d", len(finalMessages))
	}
	toolMsg := finalMessages[3]
	if toolMsg.Role != schema.Tool {
		t.Fatalf("expected tool message, got %s", toolMsg.Role)
	}
	if toolMsg.ToolCallID != "call-1" || toolMsg.ToolName != SearchInterviewNotesToolName {
		t.Fatalf("unexpected tool metadata: %#v", toolMsg)
	}
	if !strings.Contains(toolMsg.Content, "Redis 主从复制包含全量同步和增量同步") {
		t.Fatalf("tool output does not contain retrieved content: %s", toolMsg.Content)
	}
}

func TestAskReturnsDirectAnswerWhenModelDoesNotCallTool(t *testing.T) {
	r := &fakeRetriever{}
	m := &fakeToolCallingModel{
		responses: []*schema.Message{
			schema.AssistantMessage("你好，我可以帮你复习 Go 后端面试。", nil),
		},
	}

	svc, err := NewService(context.Background(), Config{
		Model:     m,
		Retriever: r,
	})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}

	got, err := svc.Ask(context.Background(), "你好")
	if err != nil {
		t.Fatalf("Ask returned error: %v", err)
	}

	if got.Answer != "你好，我可以帮你复习 Go 后端面试。" {
		t.Fatalf("unexpected answer: %s", got.Answer)
	}
	if len(got.Sources) != 0 {
		t.Fatalf("expected no sources, got %#v", got.Sources)
	}
	if r.called {
		t.Fatal("retriever should not be called when model answers directly")
	}
}

func TestAskRejectsBlankQuestion(t *testing.T) {
	svc, err := NewService(context.Background(), Config{
		Model:     &fakeToolCallingModel{},
		Retriever: &fakeRetriever{},
	})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}

	_, err = svc.Ask(context.Background(), "  ")
	if err == nil {
		t.Fatal("expected blank question error")
	}
}

func TestNewServiceRequiresDependencies(t *testing.T) {
	if _, err := NewService(context.Background(), Config{Retriever: &fakeRetriever{}}); err == nil {
		t.Fatal("expected missing model error")
	}
	if _, err := NewService(context.Background(), Config{Model: &fakeToolCallingModel{}}); err == nil {
		t.Fatal("expected missing retriever error")
	}
}

func TestAskReturnsUnknownToolError(t *testing.T) {
	m := &fakeToolCallingModel{
		responses: []*schema.Message{
			schema.AssistantMessage("", []schema.ToolCall{
				{
					ID:   "call-1",
					Type: "function",
					Function: schema.FunctionCall{
						Name:      "unknown_tool",
						Arguments: `{}`,
					},
				},
			}),
		},
	}
	svc, err := NewService(context.Background(), Config{
		Model:     m,
		Retriever: &fakeRetriever{},
	})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}

	_, err = svc.Ask(context.Background(), "Redis")
	if err == nil || !strings.Contains(err.Error(), "unknown tool") {
		t.Fatalf("expected unknown tool error, got %v", err)
	}
}

func TestAskReportsModelAndToolErrors(t *testing.T) {
	t.Run("first model call error", func(t *testing.T) {
		svc, err := NewService(context.Background(), Config{
			Model:     &fakeToolCallingModel{err: errors.New("model failed")},
			Retriever: &fakeRetriever{},
		})
		if err != nil {
			t.Fatalf("NewService returned error: %v", err)
		}
		_, err = svc.Ask(context.Background(), "Redis")
		if err == nil || !strings.Contains(err.Error(), "agent plan generation") {
			t.Fatalf("expected plan generation error, got %v", err)
		}
	})

	t.Run("first model nil response", func(t *testing.T) {
		svc, err := NewService(context.Background(), Config{
			Model:     &fakeToolCallingModel{responses: []*schema.Message{nil}},
			Retriever: &fakeRetriever{},
		})
		if err != nil {
			t.Fatalf("NewService returned error: %v", err)
		}
		_, err = svc.Ask(context.Background(), "Redis")
		if err == nil || !strings.Contains(err.Error(), "empty response") {
			t.Fatalf("expected empty response error, got %v", err)
		}
	})

	t.Run("tool argument error", func(t *testing.T) {
		svc, err := NewService(context.Background(), Config{
			Model: &fakeToolCallingModel{responses: []*schema.Message{
				schema.AssistantMessage("", []schema.ToolCall{{
					ID: "call-1",
					Function: schema.FunctionCall{
						Name:      SearchInterviewNotesToolName,
						Arguments: `{}`,
					},
				}}),
			}},
			Retriever: &fakeRetriever{},
		})
		if err != nil {
			t.Fatalf("NewService returned error: %v", err)
		}
		_, err = svc.Ask(context.Background(), "Redis")
		if err == nil || !strings.Contains(err.Error(), "run tool") {
			t.Fatalf("expected tool error, got %v", err)
		}
	})

	t.Run("final model error", func(t *testing.T) {
		svc, err := NewService(context.Background(), Config{
			Model: &fakeToolCallingModel{responses: []*schema.Message{
				schema.AssistantMessage("", []schema.ToolCall{{
					ID: "call-1",
					Function: schema.FunctionCall{
						Name:      SearchInterviewNotesToolName,
						Arguments: `{"query":"Redis"}`,
					},
				}}),
			}, errAfterResponses: errors.New("final failed")},
			Retriever: &fakeRetriever{docs: []*schema.Document{newAgentDoc("redis", "Redis", "redis.md")}},
		})
		if err != nil {
			t.Fatalf("NewService returned error: %v", err)
		}
		_, err = svc.Ask(context.Background(), "Redis")
		if err == nil || !strings.Contains(err.Error(), "agent answer generation") {
			t.Fatalf("expected final generation error, got %v", err)
		}
	})
}

func TestNewSearchInterviewNotesToolAndHelpers(t *testing.T) {
	if _, err := NewSearchInterviewNotesTool(nil, 1); err == nil {
		t.Fatal("expected missing retriever error")
	}

	searcher := &notesSearcher{retriever: &fakeRetriever{err: errors.New("retrieve failed")}, topK: 1}
	if _, err := searcher.Search(context.Background(), SearchInterviewNotesInput{}); err == nil {
		t.Fatal("expected blank query error")
	}
	if _, err := searcher.Search(context.Background(), SearchInterviewNotesInput{Query: "Redis"}); err == nil {
		t.Fatal("expected retriever error")
	}

	docs := []*schema.Document{
		nil,
		(&schema.Document{ID: "redis", Content: " Redis "}).WithScore(0.8),
	}
	results := resultsFromDocuments(docs)
	if len(results) != 1 || results[0].Source != "unknown" || results[0].Content != "Redis" {
		t.Fatalf("unexpected results: %#v", results)
	}

	converted := documentsFromSearchOutput(SearchInterviewNotesOutput{Results: []SearchInterviewNotesResult{
		{},
		{ID: "redis", Source: "redis.md", Score: 0.7, Content: "Redis"},
	}})
	if len(converted) != 1 || converted[0].ID != "redis" || converted[0].Score() != 0.7 {
		t.Fatalf("unexpected converted docs: %#v", converted)
	}
}

type fakeToolCallingModel struct {
	responses         []*schema.Message
	calls             [][]*schema.Message
	boundTools        []*schema.ToolInfo
	err               error
	errAfterResponses error
}

func (m *fakeToolCallingModel) Generate(_ context.Context, input []*schema.Message, _ ...modelcomponent.Option) (*schema.Message, error) {
	m.calls = append(m.calls, append([]*schema.Message(nil), input...))
	if m.err != nil {
		return nil, m.err
	}
	if len(m.responses) == 0 {
		if m.errAfterResponses != nil {
			return nil, m.errAfterResponses
		}
		return nil, errors.New("no fake response")
	}

	response := m.responses[0]
	m.responses = m.responses[1:]
	return response, nil
}

func (m *fakeToolCallingModel) Stream(context.Context, []*schema.Message, ...modelcomponent.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, errors.New("not implemented")
}

func (m *fakeToolCallingModel) WithTools(tools []*schema.ToolInfo) (modelcomponent.ToolCallingChatModel, error) {
	m.boundTools = append([]*schema.ToolInfo(nil), tools...)
	return m, nil
}

type fakeRetriever struct {
	docs   []*schema.Document
	err    error
	query  string
	topK   int
	called bool
}

func (r *fakeRetriever) Retrieve(_ context.Context, query string, opts ...retriever.Option) ([]*schema.Document, error) {
	r.called = true
	r.query = query
	options := retriever.GetCommonOptions(&retriever.Options{}, opts...)
	if options.TopK != nil {
		r.topK = *options.TopK
	}
	return r.docs, r.err
}

func newAgentDoc(id string, content string, source string) *schema.Document {
	return &schema.Document{
		ID:      id,
		Content: content,
		MetaData: map[string]any{
			"source": source,
		},
	}
}
