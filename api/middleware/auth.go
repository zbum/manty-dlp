package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"manty-dlp/internal/tenant"
	"manty-dlp/models"
)

const (
	TenantContextKey = "tenant"
)

func APIKeyAuth(tenantService *tenant.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error: &models.APIError{
					Code:    "UNAUTHORIZED",
					Message: "Missing X-API-Key header",
				},
			})
			return
		}

		t, err := tenantService.GetByAPIKey(c.Request.Context(), apiKey)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error: &models.APIError{
					Code:    "INTERNAL_ERROR",
					Message: "Failed to validate API key",
				},
			})
			return
		}

		if t == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error: &models.APIError{
					Code:    "INVALID_API_KEY",
					Message: "Invalid API key",
				},
			})
			return
		}

		if t.Status != models.TenantStatusActive {
			c.AbortWithStatusJSON(http.StatusForbidden, models.APIResponse{
				Success: false,
				Error: &models.APIError{
					Code:    "TENANT_INACTIVE",
					Message: "Tenant is suspended or deleted",
				},
			})
			return
		}

		c.Set(TenantContextKey, t)
		c.Next()
	}
}

func AdminAuth(adminAPIKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-Admin-Key")
		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error: &models.APIError{
					Code:    "UNAUTHORIZED",
					Message: "Missing X-Admin-Key header",
				},
			})
			return
		}

		if apiKey != adminAPIKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error: &models.APIError{
					Code:    "INVALID_ADMIN_KEY",
					Message: "Invalid admin API key",
				},
			})
			return
		}

		c.Next()
	}
}

func GetTenantFromContext(c *gin.Context) *models.Tenant {
	val, exists := c.Get(TenantContextKey)
	if !exists {
		return nil
	}
	t, ok := val.(*models.Tenant)
	if !ok {
		return nil
	}
	return t
}
