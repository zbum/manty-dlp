package parser

import (
	"bufio"
	"io"
	"strings"
)

// TextParser parses plain text files
type TextParser struct{}

// NewTextParser creates a new text parser
func NewTextParser() *TextParser {
	return &TextParser{}
}

// Parse extracts text content from a text file
func (p *TextParser) Parse(reader io.Reader) (string, error) {
	var builder strings.Builder
	scanner := bufio.NewScanner(reader)

	// Set a larger buffer for long lines
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		builder.WriteString(scanner.Text())
		builder.WriteString("\n")
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	text := strings.TrimSpace(builder.String())
	if text == "" {
		return "", ErrEmptyContent
	}

	return text, nil
}

// SupportedTypes returns the file types this parser supports
func (p *TextParser) SupportedTypes() []FileType {
	return []FileType{FileTypeText}
}

// ParseString parses a string directly
func (p *TextParser) ParseString(content string) (string, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return "", ErrEmptyContent
	}
	return content, nil
}
