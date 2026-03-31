package repository

import (
	"fmt"
	"time"

	"github.com/MrSahalImran/cloudpulse/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AlertRepository struct {
	db *gorm.DB
}

func NewAlertRepository(db *gorm.DB) *AlertRepository {
	return &AlertRepository{db: db}
}

// create a new alert record
func (r *AlertRepository) Create(alert *models.Alert) error {
	if err := r.db.Create(alert).Error; err != nil {
		return fmt.Errorf("failed to create alert: %w", err)
	}

	return nil
}

// findopenbyorg return al open alert belongin to and org newest first
func (r *AlertRepository) FindOpenByOrg(orgID uuid.UUID) ([]models.Alert, error) {
	var alerts []models.Alert
	err := r.db.Where("org_id = ? AND status = 'open'", orgID).Order("fired_at DESC").Find(&alerts).Error

	if err != nil {
		return nil, fmt.Errorf("failed to find open alerts by org: %w", err)
	}

	return alerts, nil
}

// findbyorg return all alert with optional filetrs
func (r *AlertRepository) FindByOrg(orgID uuid.UUID, status string, limit int) ([]models.Alert, error) {
	var alerts []models.Alert

	query := r.db.Where("org_id = ?", orgID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if limit <= 50 {
		limit = 50
	}

	err := query.Order("fired_at DESC").Limit(limit).Find(&alerts).Error

	if err != nil {
		return nil, fmt.Errorf("failed to find alerts by org: %w", err)
	}

	return alerts, nil
}

// findbyid return a single alert scoped by org
func (r *AlertRepository) FindByID(id, orgID uuid.UUID) (*models.Alert, error) {
	var alert models.Alert
	err := r.db.Where("id = ? AND orgID = ?", id, orgID).First(&alert).Error

	if err != nil {
		return nil, fmt.Errorf("alert not found: %w", err)
	}

	return &alert, nil
}

// fuindbyservice return all alert for a sepcific service
func (r *AlertRepository) FindByService(serviceID, orgID uuid.UUID) ([]models.Alert, error) {
	var alerts []models.Alert

	err := r.db.Where("service_id = ? AND org_id = ?", serviceID, orgID).Order("fired_at DESC").Find(&alerts).Error

	if err != nil {
		return nil, fmt.Errorf("failed to find alerts by service: %w", err)
	}

	return alerts, nil
}

// findrecentbywindow return alerts fired withn last n minutes
// this wil be used by corelation engine to group alerts into incidents
func (r *AlertRepository) FindRecentByWindow(orgID uuid.UUID, seconds int) ([]models.Alert, error) {
	var alerts []models.Alert
	cutoff := time.Now().Add(-time.Duration(seconds) * time.Second)

	err := r.db.Where("org_id = ? AND fired_at >= ? AND status = 'open'", orgID, cutoff).Order("fired_at ASC").Find(&alerts).Error

	if err != nil {
		return nil, fmt.Errorf("failed to find recent alerts by window: %w", err)
	}

	return alerts, nil
}

// reolve will amrk an alert resolved with a timestamp
func (r *AlertRepository) Resolve(id, orgID uuid.UUID) error {
	now := time.Now()

	result := r.db.Model(&models.Alert{}).Where("id = ? AND org_id =  ?", id, orgID).Updates(map[string]interface{}{
		"status":      "resolved",
		"resolved_at": now,
	})

	if result.Error != nil {
		return fmt.Errorf("failed to resolve alert: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("alert not found")
	}

	return nil
}
