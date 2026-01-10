package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"manty-dlp/models"
	"manty-dlp/parser"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	version      string
	parserMgr    *parser.Manager
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(version string, parserMgr *parser.Manager) *HealthHandler {
	return &HealthHandler{
		version:   version,
		parserMgr: parserMgr,
	}
}

// Health handles GET /health
func (h *HealthHandler) Health(c *gin.Context) {
	features := map[string]bool{
		"korean_pii":  true,
		"global_pii":  true,
		"pdf_parser":  true,
		"word_parser": true,
		"excel_parser": true,
		"hwp_parser":  true,
		"ocr":         h.parserMgr.IsOCREnabled(),
	}

	response := models.HealthResponse{
		Status:   "healthy",
		Version:  h.version,
		Features: features,
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(response))
}
