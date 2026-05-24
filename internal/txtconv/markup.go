package txtconv

import (
	"bytes"
	"fmt"

	"github.com/yuin/goldmark"
)

// MarkdownToHTML 将 Markdown 转换为 HTML 片段
type MarkdownToHTML struct{}

func (m *MarkdownToHTML) Convert(input []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := goldmark.Convert(input, &buf); err != nil {
		return nil, fmt.Errorf("Markdown 转 HTML 失败: %w", err)
	}
	return buf.Bytes(), nil
}
