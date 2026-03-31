package repository

import (
	"fmt"

	"github.com/MrSahalImran/cloudpulse/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// service repo will handl all db opertaions for service

// it receives a gormdb instance at contruction time -- dependency injection
type ServiceRepository struct {
	db *gorm.DB
}

func NewServiceRepository(db *gorm.DB) *ServiceRepository {
	return &ServiceRepository{db: db}
}

// create insert a new service rcord
func (r *ServiceRepository) Create(service *models.Service) error {
	if err := r.db.Create(service).Error; err != nil {
		return fmt.Errorf("failed to create service: %w", err)
	}

	return nil
}

// findbyorg will retur all service belongin to an org.
func (r *ServiceRepository) FindByOrg(orgID uuid.UUID) ([]models.Service, error) {
	var services []models.Service
	if err := r.db.Where("org_id = ?", orgID).Find(&services).Error; err != nil {
		return nil, fmt.Errorf("failed to find services by org: %w", err)
	}

	return services, nil
}

// findbyid will return a service by its id iif it belogs to given orgf
func (r *ServiceRepository) FindByID(id, orgID uuid.UUID) (*models.Service, error) {
	var service models.Service
	err := r.db.Where("id = ? AND org_id = ?", id, orgID).First(&service).Error

	if err != nil {
		return nil, fmt.Errorf("service not found: %w", err)
	}

	return &service, nil
}

// findbyname return a service yb name wihtin an org and env
func (r *ServiceRepository) FindByName(orgID uuid.UUID, name, environment string) (*models.Service, error) {
	var service models.Service

	err := r.db.Where("org_id = ? AND name = ? AND environment = ?", orgID, name, environment).First(&service).Error

	if err != nil {
		return nil, fmt.Errorf("service not found: %w", err)
	}

	return &service, nil
}

// update will update a service record
func (r *ServiceRepository) Update(service *models.Service) error {
	if err := r.db.Save(service).Error; err != nil {
		return fmt.Errorf("failed to update service: %w", err)
	}

	return nil
}

// delete will delete a service record
func (r *ServiceRepository) Delete(id, orgID uuid.UUID) error {
	result := r.db.Where("id = ? AND org_id = ?", id, orgID).Delete(&models.Service{})

	if result.Error != nil {
		return fmt.Errorf("failed to delete service: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("service not found")
	}

	return nil
}
