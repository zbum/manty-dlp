package parser

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
)

// OfficeParser parses Microsoft Office documents (docx, xlsx)
type OfficeParser struct{}

// NewOfficeParser creates a new Office document parser
func NewOfficeParser() *OfficeParser {
	return &OfficeParser{}
}

// Parse extracts text content from an Office document
func (p *OfficeParser) Parse(reader io.Reader) (string, error) {
	// Read all content into memory
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}

	// Try to open as a zip file
	zipReader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", ErrParseFailed
	}

	// Determine the document type and extract text
	var texts []string

	for _, file := range zipReader.File {
		// Word document
		if file.Name == "word/document.xml" {
			text, err := p.extractWordText(file)
			if err == nil {
				texts = append(texts, text)
			}
		}

		// Excel document
		if strings.HasPrefix(file.Name, "xl/worksheets/sheet") && strings.HasSuffix(file.Name, ".xml") {
			text, err := p.extractExcelText(file, zipReader)
			if err == nil {
				texts = append(texts, text)
			}
		}

		// Shared strings for Excel
		if file.Name == "xl/sharedStrings.xml" {
			// Already handled in extractExcelText
			continue
		}
	}

	result := strings.Join(texts, "\n")
	result = strings.TrimSpace(result)

	if result == "" {
		return "", ErrEmptyContent
	}

	return result, nil
}

// extractWordText extracts text from a Word document.xml file
func (p *OfficeParser) extractWordText(file *zip.File) (string, error) {
	rc, err := file.Open()
	if err != nil {
		return "", err
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return "", err
	}

	// Parse XML and extract text
	var texts []string
	decoder := xml.NewDecoder(bytes.NewReader(data))

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}

		switch t := token.(type) {
		case xml.StartElement:
			// Look for <w:t> elements (text)
			if t.Name.Local == "t" {
				var content string
				if err := decoder.DecodeElement(&content, &t); err == nil {
					texts = append(texts, content)
				}
			}
			// Handle paragraph breaks
			if t.Name.Local == "p" {
				texts = append(texts, "\n")
			}
		}
	}

	return strings.Join(texts, ""), nil
}

// extractExcelText extracts text from an Excel worksheet
func (p *OfficeParser) extractExcelText(file *zip.File, zipReader *zip.Reader) (string, error) {
	// First, load shared strings
	sharedStrings, err := p.loadSharedStrings(zipReader)
	if err != nil {
		sharedStrings = nil // Continue without shared strings
	}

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
			return "", err
		}

		switch t := token.(type) {
		case xml.StartElement:
			if t.Name.Local == "v" {
				var content string
				if err := decoder.DecodeElement(&content, &t); err == nil {
					// Check if this is a shared string reference
					if len(sharedStrings) > 0 {
						// Try to parse as index
						var idx int
						if _, err := strings.NewReader(content).Read(make([]byte, 1)); err == nil {
							if idx >= 0 && idx < len(sharedStrings) {
								texts = append(texts, sharedStrings[idx])
								continue
							}
						}
					}
					texts = append(texts, content)
				}
			}
		}
	}

	return strings.Join(texts, " "), nil
}

// loadSharedStrings loads the shared strings from an Excel file
func (p *OfficeParser) loadSharedStrings(zipReader *zip.Reader) ([]string, error) {
	var sharedStringsFile *zip.File
	for _, file := range zipReader.File {
		if file.Name == "xl/sharedStrings.xml" {
			sharedStringsFile = file
			break
		}
	}

	if sharedStringsFile == nil {
		return nil, nil
	}

	rc, err := sharedStringsFile.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, err
	}

	var strings []string
	decoder := xml.NewDecoder(bytes.NewReader(data))

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		switch t := token.(type) {
		case xml.StartElement:
			if t.Name.Local == "t" {
				var content string
				if err := decoder.DecodeElement(&content, &t); err == nil {
					strings = append(strings, content)
				}
			}
		}
	}

	return strings, nil
}

// SupportedTypes returns the file types this parser supports
func (p *OfficeParser) SupportedTypes() []FileType {
	return []FileType{FileTypeWord, FileTypeExcel}
}
