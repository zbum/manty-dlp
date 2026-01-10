//go:build ocr

package parser

import (
	"io"
	"os"
	"strings"

	"github.com/otiai10/gosseract/v2"
)

// OCRParser parses images using Tesseract OCR
type OCRParser struct {
	language string
	client   *gosseract.Client
}

// NewOCRParser creates a new OCR parser
func NewOCRParser(language string) *OCRParser {
	if language == "" {
		language = "kor+eng"
	}

	return &OCRParser{
		language: language,
	}
}

// Parse extracts text from an image using OCR
func (p *OCRParser) Parse(reader io.Reader) (string, error) {
	// Read image data
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}

	return p.ParseBytes(data)
}

// ParseBytes extracts text from image bytes
func (p *OCRParser) ParseBytes(data []byte) (string, error) {
	// Create a new client for each operation to avoid concurrency issues
	client := gosseract.NewClient()
	defer client.Close()

	// Set language
	if err := client.SetLanguage(p.language); err != nil {
		// Fall back to English if language not available
		if err := client.SetLanguage("eng"); err != nil {
			return "", err
		}
	}

	// Set image from bytes
	if err := client.SetImageFromBytes(data); err != nil {
		return "", err
	}

	// Get text
	text, err := client.Text()
	if err != nil {
		return "", err
	}

	text = strings.TrimSpace(text)
	if text == "" {
		return "", ErrEmptyContent
	}

	return text, nil
}

// ParseFile extracts text from an image file
func (p *OCRParser) ParseFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return p.ParseBytes(data)
}

// SupportedTypes returns the file types this parser supports
func (p *OCRParser) SupportedTypes() []FileType {
	return []FileType{FileTypeImage}
}

// SetLanguage sets the OCR language
func (p *OCRParser) SetLanguage(language string) {
	p.language = language
}

// IsAvailable checks if Tesseract is available
func (p *OCRParser) IsAvailable() bool {
	client := gosseract.NewClient()
	defer client.Close()

	// Try to get version to check if Tesseract is installed
	version := client.Version()
	return version != ""
}

// GetAvailableLanguages returns available Tesseract languages
func (p *OCRParser) GetAvailableLanguages() ([]string, error) {
	client := gosseract.NewClient()
	defer client.Close()

	return client.Languages, nil
}
