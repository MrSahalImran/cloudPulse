package handlers

import (
	"net/http"
	"strconv"

	"github.com/MrSahalImran/cloudpulse/internal/api/middleware"
	alertService "github.com/MrSahalImran/cloudpulse/internal/services/alert"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AlertHandler struct {
	svc alertService.Service
}

func NewAlertHandler(svc *alertService.Service) *AlertHandler {
	return &AlertHandler{svc: *svc}
}

// ingest handler POST /api/v1/alerts/ingest

func (h *AlertHandler) Ingest(c *gin.Context) {
	var input alertService.IngestAlertInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orgID := middleware.GetOrgID(c)

	alert, err := h.svc.IngestAlert(orgID, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, alert)
}

// list handler GET /api/v1/alerts
func (h *AlertHandler) List(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	status := c.Query("status")
	limitStr := c.DefaultQuery("limit", "50")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 50
	}

	alerts, err := h.svc.ListAlerts(orgID, status, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"alerts": alerts,
		"count":  len(alerts),
	})
}

// resolve handler POST /api/v1/alerts/:id/resolve
func (h *AlertHandler) Resolve(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	id, err := uuid.Parse(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid alert ID"})
		return
	}

	if err := h.svc.ResolveAlert(id, orgID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Alert resolved successfully"})
}
