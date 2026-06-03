package document

import "strings"

const (
	maxChunkRunes = 800
)

func splitByParagraph(content string) []string {
	raw := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n\n")

	chunks := make([]string, 0)
	var buf strings.Builder

	for _, p := range raw {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}

		if isMarkdownHeading(p) && buf.Len() > 0 {
			chunks = append(chunks, strings.TrimSpace(buf.String()))
			buf.Reset()
		}

		if runeLen(p) > maxChunkRunes {
			if buf.Len() > 0 {
				chunks = append(chunks, strings.TrimSpace(buf.String()))
				buf.Reset()
			}
			chunks = append(chunks, splitLongParagraph(p)...)
			continue
		}

		if buf.Len() > 0 && runeLen(buf.String())+2+runeLen(p) > maxChunkRunes {
			chunks = append(chunks, strings.TrimSpace(buf.String()))
			buf.Reset()
		}

		if buf.Len() > 0 {
			buf.WriteString("\n\n")
		}
		buf.WriteString(p)
	}

	if buf.Len() > 0 {
		chunks = append(chunks, strings.TrimSpace(buf.String()))
	}

	return chunks
}

func splitLongParagraph(paragraph string) []string {
	runes := []rune(paragraph)
	chunks := make([]string, 0, len(runes)/maxChunkRunes+1)

	for start := 0; start < len(runes); start += maxChunkRunes {
		end := start + maxChunkRunes
		if end > len(runes) {
			end = len(runes)
		}
		chunks = append(chunks, strings.TrimSpace(string(runes[start:end])))
	}

	return chunks
}

func runeLen(s string) int {
	return len([]rune(s))
}

func isMarkdownHeading(s string) bool {
	return strings.HasPrefix(s, "#")
}
