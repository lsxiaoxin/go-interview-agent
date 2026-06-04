package rag

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

const defaultTopK = 3

// Service coordinates retrieval, prompt construction, and model generation.
type Service struct {
	retriever retriever.Retriever
	model     model.BaseChatModel
	topK      int
}

// Config contains dependencies for a RAG service.
type Config struct {
	Retriever retriever.Retriever
	Model     model.BaseChatModel
	TopK      int
}

// Result is the output of one RAG question-answer call.
type Result struct {
	Answer  string
	Sources []*schema.Document
}

// NewService creates a RAG service from an Eino retriever and chat model.
func NewService(cfg Config) (*Service, error) {
	if cfg.Retriever == nil {
		return nil, fmt.Errorf("rag retriever is required")
	}
	if cfg.Model == nil {
		return nil, fmt.Errorf("rag model is required")
	}
	if cfg.TopK <= 0 {
		cfg.TopK = defaultTopK
	}

	return &Service{
		retriever: cfg.Retriever,
		model:     cfg.Model,
		topK:      cfg.TopK,
	}, nil
}

// Ask retrieves relevant documents and asks the model to answer with them.
func (s *Service) Ask(ctx context.Context, question string) (*Result, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return nil, fmt.Errorf("question is required")
	}

	docs, err := s.retriever.Retrieve(ctx, question, retriever.WithTopK(s.topK))
	if err != nil {
		return nil, fmt.Errorf("retrieve documents: %w", err)
	}

	resp, err := s.model.Generate(ctx, buildMessages(question, docs))
	if err != nil {
		return nil, fmt.Errorf("generate answer: %w", err)
	}
	if resp == nil {
		return nil, fmt.Errorf("generate answer: empty response")
	}

	return &Result{
		Answer:  strings.TrimSpace(resp.Content),
		Sources: docs,
	}, nil
}

func buildMessages(question string, docs []*schema.Document) []*schema.Message {
	return []*schema.Message{
		schema.SystemMessage("你是一个 Go 后端面试教练。请只根据用户给出的参考资料回答。"),
		schema.UserMessage(buildPrompt(question, docs)),
	}
}

func buildPrompt(question string, docs []*schema.Document) string {
	var b strings.Builder

	b.WriteString("请根据【参考资料】回答用户问题。\n\n")
	b.WriteString("要求：\n")
	b.WriteString("1. 先给出一段可以直接在面试中说出口的回答。\n")
	b.WriteString("2. 再用小白能听懂的话解释。\n")
	b.WriteString("3. 最后给出 3 个面试官可能追问的问题。\n")
	b.WriteString("4. 如果参考资料里没有相关内容，请明确说“我的笔记里没有找到依据”，不要胡编。\n")
	b.WriteString("5. 回答要适合大二学生理解，但表达要接近面试标准。\n\n")
	b.WriteString("【参考资料】\n")
	b.WriteString(buildContext(docs))
	b.WriteString("\n\n【用户问题】\n")
	b.WriteString(question)

	return b.String()
}

func buildContext(docs []*schema.Document) string {
	if len(docs) == 0 {
		return "我的笔记里没有找到相关资料。"
	}

	var b strings.Builder
	for i, doc := range docs {
		if doc == nil {
			continue
		}

		source, _ := doc.MetaData["source"].(string)
		if source == "" {
			source = "unknown"
		}

		fmt.Fprintf(&b, "[%d] source=%s score=%.3f id=%s\n", i+1, source, doc.Score(), doc.ID)
		b.WriteString(strings.TrimSpace(doc.Content))
		b.WriteString("\n\n")
	}

	return strings.TrimSpace(b.String())
}
