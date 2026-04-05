package handlers

import (
	"net/http"
	"strconv"

	"github.com/MrSahalImran/cloudpulse/internal/api/middleware"
	"github.com/MrSahalImran/cloudpulse/internal/repository"
	"github.com/MrSahalImran/cloudpulse/internal/services/ai"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type IncidentHandler struct {
	repo       *repository.IncidentRepository
	rcaService *ai.RCAService
}

func NewIncidentHandler(repo *repository.IncidentRepository, rcaService *ai.RCAService) *IncidentHandler {
	return &IncidentHandler{repo: repo, rcaService: rcaService}
}

func (h *IncidentHandler) List(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	incidents, err := h.repo.FindByOrg(orgID, status, limit)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch incidents" + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"incidents": incidents, "count": len(incidents)})
}

func (h *IncidentHandler) Get(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	id, err := uuid.Parse(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID"})
		return
	}

	incident, err := h.repo.FindByIDWithAlerts(id, orgID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"incident": incident})
}

func (h *IncidentHandler) Resolve(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	userID := middleware.GetUserID(c)

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid incident ID",
		})
		return
	}

	if err := h.repo.Resolve(id, orgID, userID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "incident resolved"})
}

func (h *IncidentHandler) GenerateRCA(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID"})
		return
	}

	// Load the incident with its alerts
	incident, err := h.repo.FindByIDWithAlerts(id, orgID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
		return
	}

	// Need at least one alert to generate RCA
	if len(incident.Alerts) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "incident has no alerts"})
		return
	}

	// Use the most severe alert as the primary context for RCA
	primaryAlert := incident.Alerts[0]

	analysis, err := h.rcaService.GenerateAndStore(c.Request.Context(), *incident, primaryAlert)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, analysis)
}

func (h *IncidentHandler) GetRCA(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID"})
		return
	}

	analysis, err := h.rcaService.GetLatestForIncident(id, orgID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no RCA found for this incident"})
		return
	}

	c.JSON(http.StatusOK, analysis)
}
