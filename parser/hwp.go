package parser

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/xml"
	"io"
	"strings"
)

// HWPParser parses HWP (Hangul Word Processor) documents
type HWPParser struct{}

// NewHWPParser creates a new HWP parser
func NewHWPParser() *HWPParser {
	return &HWPParser{}
}

// Parse extracts text content from an HWP document
func (p *HWPParser) Parse(reader io.Reader) (string, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}

	// Check if it's HWPX (new XML-based format)
	if p.isHWPX(data) {
		return p.parseHWPX(data)
	}

	// Try to parse as HWP5 (OLE-based format)
	return p.parseHWP5(data)
}

// isHWPX checks if the file is HWPX format (ZIP-based)
func (p *HWPParser) isHWPX(data []byte) bool {
	// HWPX files start with PK (ZIP signature)
	return len(data) >= 2 && data[0] == 0x50 && data[1] == 0x4B
}

// parseHWPX parses HWPX format (ZIP-based XML)
func (p *HWPParser) parseHWPX(data []byte) (string, error) {
	zipReader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", ErrParseFailed
	}

	var texts []string

	for _, file := range zipReader.File {
		// Content files are in Contents folder
		if strings.HasPrefix(file.Name, "Contents/") && strings.HasSuffix(file.Name, ".xml") {
			text, err := p.extractHWPXText(file)
			if err == nil && text != "" {
				texts = append(texts, text)
			}
		}
	}

	result := strings.Join(texts, "\n")
	result = strings.TrimSpace(result)

	if result == "" {
		return "", ErrEmptyContent
	}

	return result, nil
}

// extractHWPXText extracts text from HWPX XML content
func (p *HWPParser) extractHWPXText(file *zip.File) (string, error) {
	rc, err := file.Open()
	if err != nil {
		return "", err
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return "", err
	}

	var texts []string
	decoder := xml.NewDecoder(bytes.NewReader(data))

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue // Skip invalid tokens
		}

		switch t := token.(type) {
		case xml.CharData:
			text := strings.TrimSpace(string(t))
			if text != "" {
				texts = append(texts, text)
			}
		}
	}

	return strings.Join(texts, " "), nil
}

// HWP5 file structure constants
const (
	hwp5Signature = "HWP Document File"
)

// parseHWP5 parses HWP5 format (OLE compound document)
func (p *HWPParser) parseHWP5(data []byte) (string, error) {
	// HWP5 uses OLE compound document format (like old MS Office)
	// This is a simplified parser that extracts text from BodyText sections

	// Check HWP signature
	if len(data) < 512 {
		return "", ErrParseFailed
	}

	// OLE files start with D0 CF 11 E0
	if data[0] != 0xD0 || data[1] != 0xCF || data[2] != 0x11 || data[3] != 0xE0 {
		return "", ErrParseFailed
	}

	// Parse OLE structure to find BodyText streams
	text, err := p.extractHWP5Text(data)
	if err != nil {
		return "", err
	}

	return text, nil
}

// extractHWP5Text extracts text from HWP5 OLE structure
func (p *HWPParser) extractHWP5Text(data []byte) (string, error) {
	// Read OLE header
	if len(data) < 512 {
		return "", ErrParseFailed
	}

	// Get sector size (usually 512 bytes for HWP)
	sectorSizeExp := binary.LittleEndian.Uint16(data[30:32])
	sectorSize := 1 << sectorSizeExp

	if sectorSize < 512 || sectorSize > 4096 {
		return "", ErrParseFailed
	}

	// This is a simplified implementation
	// Full OLE parsing is complex and would require a dedicated library
	// For now, we'll search for text patterns in the file

	var texts []string

	// Look for compressed streams and try to decompress them
	for i := 0; i < len(data)-10; i++ {
		// zlib compressed data usually starts with 0x78 (0x789C for default compression)
		if data[i] == 0x78 && (data[i+1] == 0x9C || data[i+1] == 0x01 || data[i+1] == 0xDA) {
			// Try to decompress
			reader := bytes.NewReader(data[i:])
			zlibReader, err := zlib.NewReader(reader)
			if err != nil {
				continue
			}

			decompressed, err := io.ReadAll(zlibReader)
			zlibReader.Close()

			if err != nil {
				continue
			}

			// Extract Korean text (UTF-16LE or EUC-KR)
			text := p.extractKoreanText(decompressed)
			if text != "" {
				texts = append(texts, text)
			}
		}
	}

	result := strings.Join(texts, "\n")
	if result == "" {
		return "", ErrEmptyContent
	}

	return result, nil
}

// extractKoreanText extracts Korean text from binary data
func (p *HWPParser) extractKoreanText(data []byte) string {
	var texts []string
	var currentText strings.Builder

	// Try to interpret as UTF-16LE
	for i := 0; i < len(data)-1; i += 2 {
		char := binary.LittleEndian.Uint16(data[i : i+2])

		// Check if it's a printable character
		if (char >= 0x0020 && char <= 0x007E) || // ASCII
			(char >= 0xAC00 && char <= 0xD7A3) || // Korean Hangul
			(char >= 0x3131 && char <= 0x318E) { // Korean Jamo
			currentText.WriteRune(rune(char))
		} else if currentText.Len() > 0 {
			text := strings.TrimSpace(currentText.String())
			if len(text) > 3 { // Only add meaningful text
				texts = append(texts, text)
			}
			currentText.Reset()
		}
	}

	// Don't forget the last text
	if currentText.Len() > 0 {
		text := strings.TrimSpace(currentText.String())
		if len(text) > 3 {
			texts = append(texts, text)
		}
	}

	return strings.Join(texts, " ")
}

// SupportedTypes returns the file types this parser supports
func (p *HWPParser) SupportedTypes() []FileType {
	return []FileType{FileTypeHWP}
}
