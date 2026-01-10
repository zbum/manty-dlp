//go:build !ocr

package parser

import (
	"io"
)

// OCRParser is a stub when OCR is not enabled
type OCRParser struct {
	language string
}

// NewOCRParser creates a new OCR parser stub
func NewOCRParser(language string) *OCRParser {
	return &OCRParser{
		language: language,
	}
}

// Parse returns an error as OCR is not available
func (p *OCRParser) Parse(reader io.Reader) (string, error) {
	return "", ErrUnsupportedFileType
}

// ParseBytes returns an error as OCR is not available
func (p *OCRParser) ParseBytes(data []byte) (string, error) {
	return "", ErrUnsupportedFileType
}

// ParseFile returns an error as OCR is not available
func (p *OCRParser) ParseFile(path string) (string, error) {
	return "", ErrUnsupportedFileType
}

// SupportedTypes returns empty as OCR is not available
func (p *OCRParser) SupportedTypes() []FileType {
	return []FileType{}
}

// SetLanguage does nothing as OCR is not available
func (p *OCRParser) SetLanguage(language string) {
	p.language = language
}

// IsAvailable always returns false when OCR is not compiled
func (p *OCRParser) IsAvailable() bool {
	return false
}

// GetAvailableLanguages returns empty list
func (p *OCRParser) GetAvailableLanguages() ([]string, error) {
	return []string{}, nil
}
