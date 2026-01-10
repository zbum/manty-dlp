package parser

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"strings"
)

// PDFParser parses PDF files
type PDFParser struct {
	// usePdftotext indicates whether to use pdftotext command
	usePdftotext bool
}

// NewPDFParser creates a new PDF parser
func NewPDFParser() *PDFParser {
	// Check if pdftotext is available
	_, err := exec.LookPath("pdftotext")
	usePdftotext := err == nil

	return &PDFParser{
		usePdftotext: usePdftotext,
	}
}

// Parse extracts text content from a PDF file
func (p *PDFParser) Parse(reader io.Reader) (string, error) {
	// Read all content into memory
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}

	if p.usePdftotext {
		return p.parseWithPdftotext(data)
	}

	return p.parseBasic(data)
}

// parseWithPdftotext uses the pdftotext command-line tool
func (p *PDFParser) parseWithPdftotext(data []byte) (string, error) {
	// Create a temporary file
	tmpFile, err := os.CreateTemp("", "dlp-pdf-*.pdf")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		return "", err
	}
	tmpFile.Close()

	// Run pdftotext
	cmd := exec.Command("pdftotext", "-layout", tmpFile.Name(), "-")
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return "", err
	}

	text := strings.TrimSpace(out.String())
	if text == "" {
		return "", ErrEmptyContent
	}

	return text, nil
}

// parseBasic does basic PDF text extraction
// This is a fallback when pdftotext is not available
func (p *PDFParser) parseBasic(data []byte) (string, error) {
	// Basic PDF text extraction
	// This is a simplified implementation that looks for text strings in PDF
	var texts []string
	content := string(data)

	// Look for text between BT and ET markers (text objects)
	inText := false
	var currentText strings.Builder

	for i := 0; i < len(content)-1; i++ {
		if content[i] == 'B' && content[i+1] == 'T' {
			inText = true
			continue
		}
		if content[i] == 'E' && content[i+1] == 'T' {
			if currentText.Len() > 0 {
				texts = append(texts, currentText.String())
				currentText.Reset()
			}
			inText = false
			continue
		}

		if inText {
			// Look for text in parentheses or angle brackets
			if content[i] == '(' {
				j := i + 1
				for j < len(content) && content[j] != ')' {
					if content[j] == '\\' && j+1 < len(content) {
						j++ // Skip escape sequence
					}
					currentText.WriteByte(content[j])
					j++
				}
				i = j
			}
		}
	}

	// Also look for streams with FlateDecode
	// This is where compressed text often lives, but we can't decode without zlib

	result := strings.Join(texts, " ")
	result = strings.TrimSpace(result)

	if result == "" {
		// If basic parsing fails, return an error suggesting pdftotext
		return "", ErrParseFailed
	}

	return result, nil
}

// SupportedTypes returns the file types this parser supports
func (p *PDFParser) SupportedTypes() []FileType {
	return []FileType{FileTypePDF}
}

// IsAvailable returns true if PDF parsing is available
func (p *PDFParser) IsAvailable() bool {
	return p.usePdftotext
}
