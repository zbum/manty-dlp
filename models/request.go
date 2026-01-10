package models

// TextScanRequest represents a request to scan text content
type TextScanRequest struct {
	Text    string    `json:"text" binding:"required"`
	Options *ScanOptions `json:"options,omitempty"`
}

// ScanOptions represents optional scan configuration
type ScanOptions struct {
	EnabledTypes   []PIIType `json:"enabled_types,omitempty"`
	DisabledTypes  []PIIType `json:"disabled_types,omitempty"`
	IncludeContext bool      `json:"include_context,omitempty"`
	ContextLength  int       `json:"context_length,omitempty"`
}
