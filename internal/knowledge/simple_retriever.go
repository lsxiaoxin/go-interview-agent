package knowledge

import (
	"context"
	"sort"
	"strings"
	"unicode"

	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

const defaultTopK = 3

// SimpleRetriever retrieves documents by counting keyword hits.
type SimpleRetriever struct {
	docs []*schema.Document
}

type scoredDoc struct {
	doc   *schema.Document
	score float64
	index int
}

// NewSimpleRetriever creates a keyword-based retriever over in-memory docs.
func NewSimpleRetriever(docs []*schema.Document) *SimpleRetriever {
	return &SimpleRetriever{docs: docs}
}

// Retrieve returns the top matching documents for query.
func (r *SimpleRetriever) Retrieve(ctx context.Context, query string, opts ...retriever.Option) ([]*schema.Document, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	keywords := tokenize(query)
	if len(keywords) == 0 {
		return []*schema.Document{}, nil
	}

	options := retriever.GetCommonOptions(&retriever.Options{}, opts...)
	topK := defaultTopK
	if options.TopK != nil {
		topK = *options.TopK
	}
	if topK <= 0 {
		return []*schema.Document{}, nil
	}

	scored := make([]scoredDoc, 0, len(r.docs))
	for i, doc := range r.docs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if doc == nil {
			continue
		}

		score := scoreDocument(doc, keywords)
		if score <= 0 {
			continue
		}
		if options.ScoreThreshold != nil && score < *options.ScoreThreshold {
			continue
		}

		scored = append(scored, scoredDoc{
			doc:   doc,
			score: score,
			index: i,
		})
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].index < scored[j].index
		}
		return scored[i].score > scored[j].score
	})

	if len(scored) > topK {
		scored = scored[:topK]
	}

	result := make([]*schema.Document, 0, len(scored))
	for _, item := range scored {
		result = append(result, cloneDocument(item.doc).WithScore(item.score))
	}

	return result, nil
}

func scoreDocument(doc *schema.Document, keywords []string) float64 {
	content := strings.ToLower(doc.Content)
	var score float64

	for _, keyword := range keywords {
		if strings.Contains(content, keyword) {
			score++
		}
	}

	return score
}

func tokenize(query string) []string {
	seen := make(map[string]bool)
	tokens := make([]string, 0)

	for _, raw := range strings.FieldsFunc(strings.ToLower(query), isTokenSeparator) {
		token := strings.TrimSpace(raw)
		if token == "" || seen[token] {
			continue
		}
		seen[token] = true
		tokens = append(tokens, token)
	}

	return tokens
}

func isTokenSeparator(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r)
}

func cloneDocument(doc *schema.Document) *schema.Document {
	cloned := &schema.Document{
		ID:      doc.ID,
		Content: doc.Content,
	}

	if doc.MetaData != nil {
		cloned.MetaData = make(map[string]any, len(doc.MetaData))
		for key, value := range doc.MetaData {
			cloned.MetaData[key] = value
		}
	}

	return cloned
}

var _ retriever.Retriever = (*SimpleRetriever)(nil)
