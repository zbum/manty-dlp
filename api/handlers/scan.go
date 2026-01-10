package handlers

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"manty-dlp/api/middleware"
	"manty-dlp/detector"
	"manty-dlp/internal/detectionlog"
	"manty-dlp/models"
	"manty-dlp/parser"
)

// ScanHandler handles scan requests
type ScanHandler struct {
	detectorFactory *detector.TenantDetectorFactory
	parserMgr       *parser.Manager
	logService      *detectionlog.Service
}

// NewScanHandler creates a new scan handler
func NewScanHandler(detectorFactory *detector.TenantDetectorFactory, parserMgr *parser.Manager, logService *detectionlog.Service) *ScanHandler {
	return &ScanHandler{
		detectorFactory: detectorFactory,
		parserMgr:       parserMgr,
		logService:      logService,
	}
}

func (h *ScanHandler) getDetector(c *gin.Context) interface {
	Scan(text string) *models.ScanResult
	ScanWithOptions(text string, options *models.ScanOptions) *models.ScanResult
} {
	tenant := middleware.GetTenantFromContext(c)
	if tenant != nil {
		td, err := h.detectorFactory.GetDetector(c.Request.Context(), tenant.ID)
		if err == nil {
			return td
		}
	}
	return h.detectorFactory.GetBaseDetector()
}

// logDetection logs the detection result to the database
func (h *ScanHandler) logDetection(c *gin.Context, scanType models.ScanType, result *models.ScanResult, fileName, fileType string, fileSize, processingTimeMs int64) {
	if h.logService == nil {
		return
	}

	tenant := middleware.GetTenantFromContext(c)
	if tenant == nil {
		return
	}

	// Build findings summary
	summaryMap := make(map[string]*models.FindingSummary)
	var details []models.FindingDetail

	for _, r := range result.Results {
		key := string(r.Type)
		if s, ok := summaryMap[key]; ok {
			s.Count++
		} else {
			summaryMap[key] = &models.FindingSummary{
				RuleCode: key,
				RuleName: key,
				Category: getCategoryFromType(r.Type),
				Count:    1,
			}
		}

		details = append(details, models.FindingDetail{
			RuleCode:   key,
			RuleName:   key,
			Category:   getCategoryFromType(r.Type),
			Value:      r.Value,
			Masked:     r.Masked,
			Confidence: r.Confidence,
		})
	}

	var summary []models.FindingSummary
	for _, s := range summaryMap {
		summary = append(summary, *s)
	}

	req := &models.CreateDetectionLogRequest{
		TenantID:         tenant.ID,
		ScanType:         scanType,
		FileName:         fileName,
		FileType:         fileType,
		FileSize:         fileSize,
		TotalFindings:    result.Count,
		FindingsSummary:  summary,
		FindingsDetail:   details,
		ClientIP:         c.ClientIP(),
		ProcessingTimeMs: processingTimeMs,
	}

	// Log asynchronously to avoid blocking the response
	// Use background context since the request context will be cancelled after response
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = h.logService.Create(ctx, req)
	}()
}

// getCategoryFromType returns a category based on PII type
func getCategoryFromType(t models.PIIType) string {
	typeStr := string(t)
	if len(typeStr) > 7 && typeStr[:7] == "KOREAN_" {
		return "Korean PII"
	}
	return "Global PII"
}

// ScanText handles POST /api/v1/scan/text
func (h *ScanHandler) ScanText(c *gin.Context) {
	startTime := time.Now()

	var req models.TextScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("INVALID_REQUEST", "Invalid request body: "+err.Error()))
		return
	}

	if req.Text == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("EMPTY_TEXT", "Text content is required"))
		return
	}

	det := h.getDetector(c)

	// Scan the text
	var result *models.ScanResult
	if req.Options != nil {
		result = det.ScanWithOptions(req.Text, req.Options)
	} else {
		result = det.Scan(req.Text)
	}

	processingTime := time.Since(startTime).Milliseconds()

	// Log the detection
	h.logDetection(c, models.ScanTypeText, result, "", "", int64(len(req.Text)), processingTime)

	c.JSON(http.StatusOK, models.NewSuccessResponse(result))
}

// ScanFile handles POST /api/v1/scan/file
func (h *ScanHandler) ScanFile(c *gin.Context) {
	startTime := time.Now()

	// Get uploaded file
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("NO_FILE", "No file uploaded"))
		return
	}
	defer file.Close()

	// Read file content
	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("READ_ERROR", "Failed to read file"))
		return
	}

	// Parse the file
	parseResult, err := h.parserMgr.ParseBytes(header.Filename, data)
	if err != nil {
		if err == parser.ErrUnsupportedFileType {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse("UNSUPPORTED_FILE", "Unsupported file type"))
			return
		}
		if err == parser.ErrEmptyContent {
			c.JSON(http.StatusOK, models.NewSuccessResponse(models.FileScanResponse{
				ScanResult: models.ScanResult{
					Found:   false,
					Count:   0,
					Results: []models.DetectionResult{},
				},
				FileName:    header.Filename,
				FileType:    "unknown",
				FileSize:    header.Size,
				ProcessTime: time.Since(startTime).Milliseconds(),
			}))
			return
		}
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("PARSE_ERROR", "Failed to parse file: "+err.Error()))
		return
	}

	det := h.getDetector(c)

	// Scan the parsed text
	scanResult := det.Scan(parseResult.Text)

	processingTime := time.Since(startTime).Milliseconds()

	response := models.FileScanResponse{
		ScanResult:  *scanResult,
		FileName:    header.Filename,
		FileType:    string(parseResult.FileType),
		FileSize:    header.Size,
		ProcessTime: processingTime,
	}

	// Log the detection
	h.logDetection(c, models.ScanTypeFile, scanResult, header.Filename, string(parseResult.FileType), header.Size, processingTime)

	c.JSON(http.StatusOK, models.NewSuccessResponse(response))
}

// ScanMultiple handles POST /api/v1/scan/files
func (h *ScanHandler) ScanMultiple(c *gin.Context) {
	startTime := time.Now()

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("INVALID_FORM", "Invalid multipart form"))
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("NO_FILES", "No files uploaded"))
		return
	}

	det := h.getDetector(c)
	var results []models.FileScanResponse

	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			continue
		}

		data, err := io.ReadAll(file)
		file.Close()
		if err != nil {
			continue
		}

		parseResult, err := h.parserMgr.ParseBytes(fileHeader.Filename, data)
		if err != nil {
			results = append(results, models.FileScanResponse{
				ScanResult: models.ScanResult{
					Found:   false,
					Count:   0,
					Results: []models.DetectionResult{},
				},
				FileName: fileHeader.Filename,
				FileType: "error",
				FileSize: fileHeader.Size,
			})
			continue
		}

		scanResult := det.Scan(parseResult.Text)
		results = append(results, models.FileScanResponse{
			ScanResult: *scanResult,
			FileName:   fileHeader.Filename,
			FileType:   string(parseResult.FileType),
			FileSize:   fileHeader.Size,
		})
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(gin.H{
		"files":        results,
		"total_files":  len(files),
		"process_time": time.Since(startTime).Milliseconds(),
	}))
}
