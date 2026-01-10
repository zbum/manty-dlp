package models

import (
	"database/sql"
	"encoding/json"
	"time"
)

type ScanType string

const (
	ScanTypeText ScanType = "text"
	ScanTypeFile ScanType = "file"
)

// FindingSummary represents a summary of findings by rule
type FindingSummary struct {
	RuleCode string `json:"rule_code"`
	RuleName string `json:"rule_name"`
	Category string `json:"category"`
	Count    int    `json:"count"`
}

// FindingDetail represents detailed finding information
type FindingDetail struct {
	RuleCode   string  `json:"rule_code"`
	RuleName   string  `json:"rule_name"`
	Category   string  `json:"category"`
	Value      string  `json:"value"`
	Masked     string  `json:"masked"`
	Confidence float64 `json:"confidence"`
	Location   string  `json:"location,omitempty"`
}

// DetectionLog represents a detection log entry
type DetectionLog struct {
	ID               uint64         `db:"id" json:"id"`
	TenantID         uint64         `db:"tenant_id" json:"tenant_id"`
	ScanType         ScanType       `db:"scan_type" json:"scan_type"`
	FileName         sql.NullString `db:"file_name" json:"file_name,omitempty"`
	FileType         sql.NullString `db:"file_type" json:"file_type,omitempty"`
	FileSize         sql.NullInt64  `db:"file_size" json:"file_size,omitempty"`
	TotalFindings    int            `db:"total_findings" json:"total_findings"`
	FindingsSummary  []byte         `db:"findings_summary" json:"-"`
	FindingsDetail   []byte         `db:"findings_detail" json:"-"`
	ClientIP         sql.NullString `db:"client_ip" json:"client_ip,omitempty"`
	RequestID        sql.NullString `db:"request_id" json:"request_id,omitempty"`
	ProcessingTimeMs sql.NullInt64  `db:"processing_time_ms" json:"processing_time_ms,omitempty"`
	CreatedAt        time.Time      `db:"created_at" json:"created_at"`
}

// GetFindingsSummary returns parsed findings summary
func (d *DetectionLog) GetFindingsSummary() []FindingSummary {
	if d.FindingsSummary == nil {
		return nil
	}
	var summary []FindingSummary
	_ = json.Unmarshal(d.FindingsSummary, &summary)
	return summary
}

// GetFindingsDetail returns parsed findings detail
func (d *DetectionLog) GetFindingsDetail() []FindingDetail {
	if d.FindingsDetail == nil {
		return nil
	}
	var detail []FindingDetail
	_ = json.Unmarshal(d.FindingsDetail, &detail)
	return detail
}

// DetectionLogResponse is the response DTO for detection log
type DetectionLogResponse struct {
	ID               uint64           `json:"id"`
	TenantID         uint64           `json:"tenant_id"`
	TenantName       string           `json:"tenant_name,omitempty"`
	ScanType         ScanType         `json:"scan_type"`
	FileName         string           `json:"file_name,omitempty"`
	FileType         string           `json:"file_type,omitempty"`
	FileSize         int64            `json:"file_size,omitempty"`
	TotalFindings    int              `json:"total_findings"`
	FindingsSummary  []FindingSummary `json:"findings_summary,omitempty"`
	FindingsDetail   []FindingDetail  `json:"findings_detail,omitempty"`
	ClientIP         string           `json:"client_ip,omitempty"`
	RequestID        string           `json:"request_id,omitempty"`
	ProcessingTimeMs int64            `json:"processing_time_ms,omitempty"`
	CreatedAt        time.Time        `json:"created_at"`
}

// ToResponse converts DetectionLog to DetectionLogResponse
func (d *DetectionLog) ToResponse(includeDetail bool) *DetectionLogResponse {
	resp := &DetectionLogResponse{
		ID:              d.ID,
		TenantID:        d.TenantID,
		ScanType:        d.ScanType,
		TotalFindings:   d.TotalFindings,
		FindingsSummary: d.GetFindingsSummary(),
		CreatedAt:       d.CreatedAt,
	}

	if d.FileName.Valid {
		resp.FileName = d.FileName.String
	}
	if d.FileType.Valid {
		resp.FileType = d.FileType.String
	}
	if d.FileSize.Valid {
		resp.FileSize = d.FileSize.Int64
	}
	if d.ClientIP.Valid {
		resp.ClientIP = d.ClientIP.String
	}
	if d.RequestID.Valid {
		resp.RequestID = d.RequestID.String
	}
	if d.ProcessingTimeMs.Valid {
		resp.ProcessingTimeMs = d.ProcessingTimeMs.Int64
	}

	if includeDetail {
		resp.FindingsDetail = d.GetFindingsDetail()
	}

	return resp
}

// CreateDetectionLogRequest is used to create a detection log
type CreateDetectionLogRequest struct {
	TenantID         uint64
	ScanType         ScanType
	FileName         string
	FileType         string
	FileSize         int64
	TotalFindings    int
	FindingsSummary  []FindingSummary
	FindingsDetail   []FindingDetail
	ClientIP         string
	RequestID        string
	ProcessingTimeMs int64
}

// DetectionLogListResponse is the response for listing detection logs
type DetectionLogListResponse struct {
	Logs       []*DetectionLogResponse `json:"logs"`
	Pagination *Pagination             `json:"pagination"`
}
