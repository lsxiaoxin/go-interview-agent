package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"go-interview-agent/internal/rag"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

const defaultTopK = 3

type Service struct {
	model model.ToolCallingChatModel
	tools map[string]tool.InvokableTool
}

type Config struct {
	Model     model.ToolCallingChatModel
	Retriever retriever.Retriever
	TopK      int
}

func NewService(ctx context.Context, cfg Config) (*Service, error) {
	if cfg.Model == nil {
		return nil, fmt.Errorf("agent model is required")
	}
	if cfg.Retriever == nil {
		return nil, fmt.Errorf("agent retriever is required")
	}
	if cfg.TopK <= 0 {
		cfg.TopK = defaultTopK
	}

	searchTool, err := NewSearchInterviewNotesTool(cfg.Retriever, cfg.TopK)
	if err != nil {
		return nil, fmt.Errorf("create search interview notes tool: %w", err)
	}
	searchToolInfo, err := searchTool.Info(ctx)
	if err != nil {
		return nil, fmt.Errorf("get search interview notes tool info: %w", err)
	}

	boundModel, err := cfg.Model.WithTools([]*schema.ToolInfo{searchToolInfo})
	if err != nil {
		return nil, fmt.Errorf("bind agent tools: %w", err)
	}

	return &Service{
		model: boundModel,
		tools: map[string]tool.InvokableTool{
			SearchInterviewNotesToolName: searchTool,
		},
	}, nil
}

func (s *Service) Ask(ctx context.Context, question string) (*rag.Result, error) {
	if s == nil {
		return nil, fmt.Errorf("agent service is nil")
	}

	question = strings.TrimSpace(question)
	if question == "" {
		return nil, fmt.Errorf("question is required")
	}

	messages := buildAgentMessages(question)
	firstResp, err := s.model.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("agent plan generation: %w", err)
	}
	if firstResp == nil {
		return nil, fmt.Errorf("agent plan generation: empty response")
	}

	if len(firstResp.ToolCalls) == 0 {
		return &rag.Result{
			Answer: strings.TrimSpace(firstResp.Content),
		}, nil
	}

	messages = append(messages, firstResp)
	sources := make([]*schema.Document, 0)
	for _, call := range firstResp.ToolCalls {
		toolName := strings.TrimSpace(call.Function.Name)
		invokable, ok := s.tools[toolName]
		if !ok {
			return nil, fmt.Errorf("agent requested unknown tool %q", toolName)
		}

		output, err := invokable.InvokableRun(ctx, call.Function.Arguments)
		if err != nil {
			return nil, fmt.Errorf("run tool %s: %w", toolName, err)
		}

		messages = append(messages, schema.ToolMessage(output, call.ID, schema.WithToolName(toolName)))
		parsedOutput, err := parseSearchInterviewNotesOutput(output)
		if err != nil {
			return nil, fmt.Errorf("parse tool %s output: %w", toolName, err)
		}
		sources = append(sources, documentsFromSearchOutput(parsedOutput)...)
	}

	finalResp, err := s.model.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("agent answer generation: %w", err)
	}
	if finalResp == nil {
		return nil, fmt.Errorf("agent answer generation: empty response")
	}

	return &rag.Result{
		Answer:  strings.TrimSpace(finalResp.Content),
		Sources: sources,
	}, nil
}

func buildAgentMessages(question string) []*schema.Message {
	return []*schema.Message{
		schema.SystemMessage(agentSystemPrompt()),
		schema.UserMessage(question),
	}
}

func agentSystemPrompt() string {
	return strings.Join([]string{
		"你是一个 Go 后端面试教练。",
		"你可以使用工具 search_interview_notes 查询本地面试笔记。",
		"当用户问题涉及 Go、Redis、MySQL、项目经历、后端面试题或技术概念时，必须先调用 search_interview_notes。",
		"普通寒暄或与面试知识无关的问题可以不调用工具，直接简短回答。",
		"最终回答要求：先给出一段可以直接在面试中说出口的回答，再用小白能听懂的话解释，最后给出 3 个面试官可能追问的问题。",
		"如果工具结果为空或没有相关依据，请明确说“我的笔记里没有找到依据”，不要胡编。",
		"回答要适合大二学生理解，但表达要接近面试标准。",
	}, "\n")
}

func parseSearchInterviewNotesOutput(raw string) (SearchInterviewNotesOutput, error) {
	var output SearchInterviewNotesOutput
	if err := json.Unmarshal([]byte(raw), &output); err != nil {
		return SearchInterviewNotesOutput{}, err
	}
	return output, nil
}
