package handlers

import (
	"net/http"

	"github.com/MrSahalImran/cloudpulse/internal/api/middleware"
	alertService "github.com/MrSahalImran/cloudpulse/internal/services/alert"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// handle http request for service management
type ServiceHandler struct {
	svc alertService.Service
}

func NewServiceHandler(svc *alertService.Service) *ServiceHandler {
	return &ServiceHandler{svc: *svc}
}

// creates handler POST /api/v1/services
func (h *ServiceHandler) Create(c *gin.Context) {
	var input alertService.CreateServiceInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}

	orgID := middleware.GetOrgID(c)

	service, err := h.svc.CreateService(orgID, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, service)
}

// list handler GET /api/v1/services
func (h *ServiceHandler) List(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	services, err := h.svc.ListServices(orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"services": services,
		"count":    len(services),
	})

}

// get handler GET /api/v1/services/:id
func (h *ServiceHandler) Get(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid service ID"})
		return
	}

	service, err := h.svc.GetService(id, orgID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Service not found"})
		return
	}

	c.JSON(http.StatusOK, service)
}

// delete handler DELETE /api/v1/services/:id
func (h *ServiceHandler) Delete(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid service ID"})
		return
	}

	err = h.svc.DeleteService(id, orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, gin.H{"message": "Service deleted successfully"})
}
