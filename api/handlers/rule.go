package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"manty-dlp/api/middleware"
	"manty-dlp/internal/rule"
	"manty-dlp/models"
)

type RuleHandler struct {
	service *rule.Service
}

func NewRuleHandler(service *rule.Service) *RuleHandler {
	return &RuleHandler{service: service}
}

func (h *RuleHandler) GetSystemRules(c *gin.Context) {
	tenant := middleware.GetTenantFromContext(c)
	if tenant == nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "UNAUTHORIZED",
				Message: "Tenant not found in context",
			},
		})
		return
	}

	rules, err := h.service.GetSystemRulesWithSettings(c.Request.Context(), tenant.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "GET_RULES_FAILED",
				Message: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"rules": rules,
		},
	})
}

func (h *RuleHandler) UpdateSystemRuleSetting(c *gin.Context) {
	tenant := middleware.GetTenantFromContext(c)
	if tenant == nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "UNAUTHORIZED",
				Message: "Tenant not found in context",
			},
		})
		return
	}

	ruleCode := c.Param("code")

	var req models.UpdateSystemRuleSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "INVALID_REQUEST",
				Message: err.Error(),
			},
		})
		return
	}

	if err := h.service.UpdateSystemRuleSetting(c.Request.Context(), tenant.ID, ruleCode, &req); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "UPDATE_FAILED",
				Message: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    map[string]string{"message": "Rule setting updated successfully"},
	})
}

func (h *RuleHandler) BatchUpdateSystemRuleSettings(c *gin.Context) {
	tenant := middleware.GetTenantFromContext(c)
	if tenant == nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "UNAUTHORIZED",
				Message: "Tenant not found in context",
			},
		})
		return
	}

	var req models.BatchUpdateSystemRuleSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "INVALID_REQUEST",
				Message: err.Error(),
			},
		})
		return
	}

	if err := h.service.BatchUpdateSystemRuleSettings(c.Request.Context(), tenant.ID, &req); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "UPDATE_FAILED",
				Message: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    map[string]string{"message": "Rule settings updated successfully"},
	})
}

func (h *RuleHandler) GetCustomRules(c *gin.Context) {
	tenant := middleware.GetTenantFromContext(c)
	if tenant == nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "UNAUTHORIZED",
				Message: "Tenant not found in context",
			},
		})
		return
	}

	rules, err := h.service.GetCustomRules(c.Request.Context(), tenant.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "GET_RULES_FAILED",
				Message: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"rules": rules,
		},
	})
}

func (h *RuleHandler) CreateCustomRule(c *gin.Context) {
	tenant := middleware.GetTenantFromContext(c)
	if tenant == nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "UNAUTHORIZED",
				Message: "Tenant not found in context",
			},
		})
		return
	}

	var req models.CreateCustomRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "INVALID_REQUEST",
				Message: err.Error(),
			},
		})
		return
	}

	rule, err := h.service.CreateCustomRule(c.Request.Context(), tenant.ID, tenant.MaxCustomRules, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "CREATE_FAILED",
				Message: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Data:    rule,
	})
}

func (h *RuleHandler) UpdateCustomRule(c *gin.Context) {
	tenant := middleware.GetTenantFromContext(c)
	if tenant == nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "UNAUTHORIZED",
				Message: "Tenant not found in context",
			},
		})
		return
	}

	ruleCode := c.Param("code")

	var req models.UpdateCustomRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "INVALID_REQUEST",
				Message: err.Error(),
			},
		})
		return
	}

	rule, err := h.service.UpdateCustomRule(c.Request.Context(), tenant.ID, ruleCode, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "UPDATE_FAILED",
				Message: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    rule,
	})
}

func (h *RuleHandler) DeleteCustomRule(c *gin.Context) {
	tenant := middleware.GetTenantFromContext(c)
	if tenant == nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "UNAUTHORIZED",
				Message: "Tenant not found in context",
			},
		})
		return
	}

	ruleCode := c.Param("code")

	if err := h.service.DeleteCustomRule(c.Request.Context(), tenant.ID, ruleCode); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "DELETE_FAILED",
				Message: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    map[string]string{"message": "Custom rule deleted successfully"},
	})
}

func (h *RuleHandler) TestCustomRule(c *gin.Context) {
	var req models.TestCustomRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "INVALID_REQUEST",
				Message: err.Error(),
			},
		})
		return
	}

	result := h.service.TestCustomRule(c.Request.Context(), &req)

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    result,
	})
}
