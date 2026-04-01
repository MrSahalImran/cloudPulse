package repository

import (
	"fmt"
	"time"

	"github.com/MrSahalImran/cloudpulse/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IncidentRepository struct {
	db *gorm.DB
}

func NewIncidentRepository(db *gorm.DB) *IncidentRepository {
	return &IncidentRepository{
		db: db,
	}
}

// create a new incdient reocrd.
func (r *IncidentRepository) Create(incident *models.Incident) error {
	if err := r.db.Create(incident).Error; err != nil {
		return fmt.Errorf("failed to create incident: %w", err)
	}
	return nil
}

// addalert link alert to inciden usin join
func (r *IncidentRepository) AddAlert(incidentID, alertID uuid.UUID) error {
	join := models.IncidentAlert{
		IncidentID: incidentID,
		AlertID:    alertID,
	}

	err := r.db.Where(join).FirstOrCreate(&join).Error
	if err != nil {
		return fmt.Errorf("failed to link alert to incident: %w", err)
	}
	return nil
}

// fundOpenorg retunr all open incidet for any org
func (r *IncidentRepository) FindOpenByOrg(orgID uuid.UUID) ([]models.Incident, error) {
	var incidents []models.Incident
	err := r.db.Where("org_id = ? AND status = 'open'", orgID).Order("started_at DESC").Find(&incidents).Error

	if err != nil {
		return nil, fmt.Errorf("failed to fetch incidents: %w", err)
	}
	return incidents, nil
}

// FindByOrg returns all incidents with optional status filter.
func (r *IncidentRepository) FindByOrg(orgID uuid.UUID, status string, limit int) ([]models.Incident, error) {
	var incidents []models.Incident
	query := r.db.Where("org_id = ?", orgID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if limit <= 0 {
		limit = 50
	}
	err := query.Order("started_at DESC").Limit(limit).Find(&incidents).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch incidents: %w", err)
	}
	return incidents, nil
}

// findBYidWithAlerts fetch single incident and preloads its alerts.
func (r *IncidentRepository) FindByIDWithAlerts(id, orgID uuid.UUID) (*models.Incident, error) {
	var incident models.Incident
	err := r.db.Preload("Alerts").Where("id = ? AND org_id = ?", id, orgID).First(&incident).Error

	if err != nil {
		return nil, fmt.Errorf("incident not found: %w", err)
	}
	return &incident, nil
}

// findopenincideForOrg find the most recent open incident within the window
// this iw what corelation engine wil use to diecide wheteher to create a new incideint or link to existing one.
func (r *IncidentRepository) FindOpenIncidentForOrg(orgID uuid.UUID, since time.Time) (*models.Incident, error) {
	var incident models.Incident
	err := r.db.Where("org_id = ? AND status = 'open' AND started_at >= ?", orgID, since).Order("started_at DESC").First(&incident).Error

	if err != nil {
		return nil, fmt.Errorf("no open incident found: %w", err)
	}

	return &incident, nil
}

// resolve marks an incidnt as reoslved
func (r *IncidentRepository) Resolve(id, orgID uuid.UUID, resolvedBy uuid.UUID) error {

	now := time.Now()
	result := r.db.Model(&models.Incident{}).Where("id = ? AND org_id = ?", id, orgID).Updates(map[string]interface{}{
		"status":      "resolved",
		"resolved_at": &now,
		"resolved_by": &resolvedBy,
	})

	if result.Error != nil {
		return fmt.Errorf("failed to resolve incident: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("incident not found or already resolved")
	}

	return nil
}
