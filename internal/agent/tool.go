package agent

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

const SearchInterviewNotesToolName = "search_interview_notes"

type SearchInterviewNotesInput struct {
	Query string `json:"query" jsonschema:"description=The interview question or topic to search in local notes."`
}

type SearchInterviewNotesOutput struct {
	Query   string                       `json:"query"`
	Results []SearchInterviewNotesResult `json:"results"`
}

type SearchInterviewNotesResult struct {
	ID      string  `json:"id"`
	Source  string  `json:"source"`
	Score   float64 `json:"score"`
	Content string  `json:"content"`
}

type notesSearcher struct {
	retriever retriever.Retriever
	topK      int
}

func NewSearchInterviewNotesTool(r retriever.Retriever, topK int) (tool.InvokableTool, error) {
	if r == nil {
		return nil, fmt.Errorf("retriever is required")
	}
	if topK <= 0 {
		topK = defaultTopK
	}

	searcher := &notesSearcher{
		retriever: r,
		topK:      topK,
	}

	return toolutils.InferTool[SearchInterviewNotesInput, SearchInterviewNotesOutput](
		SearchInterviewNotesToolName,
		"Search local Go backend interview notes and return relevant chunks with source metadata.",
		searcher.Search,
	)
}

func (s *notesSearcher) Search(ctx context.Context, input SearchInterviewNotesInput) (SearchInterviewNotesOutput, error) {
	query := strings.TrimSpace(input.Query)
	if query == "" {
		return SearchInterviewNotesOutput{}, fmt.Errorf("query is required")
	}

	docs, err := s.retriever.Retrieve(ctx, query, retriever.WithTopK(s.topK))
	if err != nil {
		return SearchInterviewNotesOutput{}, fmt.Errorf("retrieve notes: %w", err)
	}

	return SearchInterviewNotesOutput{
		Query:   query,
		Results: resultsFromDocuments(docs),
	}, nil
}

func resultsFromDocuments(docs []*schema.Document) []SearchInterviewNotesResult {
	results := make([]SearchInterviewNotesResult, 0, len(docs))
	for _, doc := range docs {
		if doc == nil {
			continue
		}

		source, _ := doc.MetaData["source"].(string)
		if source == "" {
			source = "unknown"
		}

		results = append(results, SearchInterviewNotesResult{
			ID:      doc.ID,
			Source:  source,
			Score:   doc.Score(),
			Content: strings.TrimSpace(doc.Content),
		})
	}
	return results
}

func documentsFromSearchOutput(output SearchInterviewNotesOutput) []*schema.Document {
	docs := make([]*schema.Document, 0, len(output.Results))
	for _, result := range output.Results {
		if strings.TrimSpace(result.ID) == "" && strings.TrimSpace(result.Content) == "" {
			continue
		}

		source := strings.TrimSpace(result.Source)
		if source == "" {
			source = "unknown"
		}

		docs = append(docs, (&schema.Document{
			ID:      result.ID,
			Content: result.Content,
			MetaData: map[string]any{
				"source": source,
			},
		}).WithScore(result.Score))
	}
	return docs
}
