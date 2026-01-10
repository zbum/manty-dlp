package parser

import (
	"errors"
	"io"
	"path/filepath"
	"strings"
)

// FileType represents the type of file
type FileType string

const (
	FileTypeText    FileType = "text"
	FileTypePDF     FileType = "pdf"
	FileTypeWord    FileType = "docx"
	FileTypeExcel   FileType = "xlsx"
	FileTypeHWP     FileType = "hwp"
	FileTypeImage   FileType = "image"
	FileTypeUnknown FileType = "unknown"
)

// Parser interface for document parsing
type Parser interface {
	// Parse extracts text content from the document
	Parse(reader io.Reader) (string, error)
	// SupportedTypes returns the file types this parser supports
	SupportedTypes() []FileType
}

// ParseResult contains the parsed content and metadata
type ParseResult struct {
	Text     string
	FileType FileType
	Metadata map[string]string
}

var (
	ErrUnsupportedFileType = errors.New("unsupported file type")
	ErrEmptyContent        = errors.New("empty content")
	ErrParseFailed         = errors.New("failed to parse document")
)

// DetectFileType detects the file type from filename
func DetectFileType(filename string) FileType {
	ext := strings.ToLower(filepath.Ext(filename))

	switch ext {
	case ".txt", ".log", ".csv", ".json", ".xml", ".html", ".md":
		return FileTypeText
	case ".pdf":
		return FileTypePDF
	case ".doc", ".docx":
		return FileTypeWord
	case ".xls", ".xlsx":
		return FileTypeExcel
	case ".hwp", ".hwpx":
		return FileTypeHWP
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tiff", ".tif", ".webp":
		return FileTypeImage
	default:
		return FileTypeUnknown
	}
}

// DetectFileTypeFromMIME detects the file type from MIME type
func DetectFileTypeFromMIME(mimeType string) FileType {
	mimeType = strings.ToLower(mimeType)

	switch {
	case strings.HasPrefix(mimeType, "text/"):
		return FileTypeText
	case mimeType == "application/pdf":
		return FileTypePDF
	case strings.Contains(mimeType, "wordprocessingml") || mimeType == "application/msword":
		return FileTypeWord
	case strings.Contains(mimeType, "spreadsheetml") || mimeType == "application/vnd.ms-excel":
		return FileTypeExcel
	case strings.Contains(mimeType, "hwp"):
		return FileTypeHWP
	case strings.HasPrefix(mimeType, "image/"):
		return FileTypeImage
	default:
		return FileTypeUnknown
	}
}
