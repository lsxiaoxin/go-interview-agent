package document

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino/schema"
)

// LoadMarkdownFile reads one Markdown file and turns it into Eino documents.
func LoadMarkdownFile(path string) ([]*schema.Document, error) {
	return LoadFile(path)
}

// LoadDir loads every Markdown or TXT file under dir.
func LoadDir(dir string) ([]*schema.Document, error) {
	docs := make([]*schema.Document, 0)

	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !isSupportedFile(path) {
			return nil
		}

		fileDocs, err := LoadFile(path)
		if err != nil {
			return err
		}
		docs = append(docs, fileDocs...)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return docs, nil
}

// LoadFile reads a Markdown or TXT file and splits it into chunk documents.
func LoadFile(path string) ([]*schema.Document, error) {
	if !isSupportedFile(path) {
		return nil, fmt.Errorf("unsupported document file type: %s", filepath.Ext(path))
	}

	bs, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	parts := splitByParagraph(string(bs))
	docs := make([]*schema.Document, 0, len(parts))
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}

		docs = append(docs, &schema.Document{
			ID:      fmt.Sprintf("%s#chunk-%d", path, i+1),
			Content: p,
			MetaData: map[string]any{
				"source": path,
			},
		})
	}

	return docs, nil
}

func isSupportedFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".md" || ext == ".txt"
}
