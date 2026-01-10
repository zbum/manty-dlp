package parser

import (
	"bytes"
	"io"
	"sync"

	"manty-dlp/config"
)

// Manager manages all document parsers
type Manager struct {
	textParser   *TextParser
	pdfParser    *PDFParser
	officeParser *OfficeParser
	hwpParser    *HWPParser
	ocrParser    *OCRParser
	ocrEnabled   bool
	mu           sync.RWMutex
}

// NewManager creates a new parser manager
func NewManager(cfg *config.OCRConfig) *Manager {
	m := &Manager{
		textParser:   NewTextParser(),
		pdfParser:    NewPDFParser(),
		officeParser: NewOfficeParser(),
		hwpParser:    NewHWPParser(),
		ocrEnabled:   cfg.Enabled,
	}

	if cfg.Enabled {
		m.ocrParser = NewOCRParser(cfg.Language)
	}

	return m
}

// Parse parses a file and returns extracted text
func (m *Manager) Parse(filename string, reader io.Reader) (*ParseResult, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	fileType := DetectFileType(filename)

	// Read all data first
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	var text string

	switch fileType {
	case FileTypeText:
		text, err = m.textParser.Parse(bytes.NewReader(data))
	case FileTypePDF:
		text, err = m.pdfParser.Parse(bytes.NewReader(data))
	case FileTypeWord, FileTypeExcel:
		text, err = m.officeParser.Parse(bytes.NewReader(data))
	case FileTypeHWP:
		text, err = m.hwpParser.Parse(bytes.NewReader(data))
	case FileTypeImage:
		if m.ocrEnabled && m.ocrParser != nil {
			text, err = m.ocrParser.ParseBytes(data)
		} else {
			return nil, ErrUnsupportedFileType
		}
	default:
		// Try text parsing as fallback
		text, err = m.textParser.Parse(bytes.NewReader(data))
		if err != nil {
			return nil, ErrUnsupportedFileType
		}
	}

	if err != nil {
		return nil, err
	}

	return &ParseResult{
		Text:     text,
		FileType: fileType,
		Metadata: map[string]string{
			"filename": filename,
		},
	}, nil
}

// ParseBytes parses file content from bytes
func (m *Manager) ParseBytes(filename string, data []byte) (*ParseResult, error) {
	return m.Parse(filename, bytes.NewReader(data))
}

// ParseText parses plain text directly
func (m *Manager) ParseText(text string) (*ParseResult, error) {
	return &ParseResult{
		Text:     text,
		FileType: FileTypeText,
		Metadata: map[string]string{},
	}, nil
}

// GetSupportedTypes returns all supported file types
func (m *Manager) GetSupportedTypes() []FileType {
	types := []FileType{
		FileTypeText,
		FileTypePDF,
		FileTypeWord,
		FileTypeExcel,
		FileTypeHWP,
	}

	if m.ocrEnabled {
		types = append(types, FileTypeImage)
	}

	return types
}

// IsOCREnabled returns whether OCR is enabled
func (m *Manager) IsOCREnabled() bool {
	return m.ocrEnabled && m.ocrParser != nil && m.ocrParser.IsAvailable()
}
