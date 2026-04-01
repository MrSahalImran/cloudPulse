package alert

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/MrSahalImran/cloudpulse/internal/models"
	"github.com/MrSahalImran/cloudpulse/internal/repository"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// sevice laryer will contiane all business lgoic fore alert and service
type Service struct {
	alertRepo   *repository.AlertRepository
	serviceRepo *repository.ServiceRepository

	engine CorrelationEngine
}

type CorrelationEngine interface {
	ProcessAlert(alert models.Alert)
}

func NewService(alertRepo *repository.AlertRepository, serviceRepo *repository.ServiceRepository, engine CorrelationEngine) *Service {
	return &Service{
		alertRepo:   alertRepo,
		serviceRepo: serviceRepo,
		engine:      engine,
	}
}

// SERVICE METHODS

// createserviceinput is what handler pases in after validating the request.
type CreateServiceInput struct {
	Name        string `json:"name" binding:"required"`
	Environment string `json:"environment"`
}

func (s *Service) CreateService(orgID uuid.UUID, input CreateServiceInput) (*models.Service, error) {

	env := input.Environment
	if env == "" {
		env = "production"
	}

	// check if servic with this namealerdy exists in this env+org

	existing, err := s.serviceRepo.FindByName(orgID, input.Name, env)

	if err == nil && existing != nil {
		return nil, fmt.Errorf("Service '%s' already exists in environment", input.Name)
	}

	service := &models.Service{
		Base:        models.Base{ID: uuid.New()},
		OrgID:       orgID,
		Name:        input.Name,
		Environment: env,
		Metadata:    datatypes.JSON([]byte("{}")),
	}

	if err := s.serviceRepo.Create(service); err != nil {
		return nil, fmt.Errorf("failed to create service: %w", err)
	}

	return service, nil
}

func (s *Service) ListServices(orgID uuid.UUID) ([]models.Service, error) {
	return s.serviceRepo.FindByOrg(orgID)
}

func (s *Service) GetService(id, orgID uuid.UUID) (*models.Service, error) {
	return s.serviceRepo.FindByID(id, orgID)
}

func (s *Service) DeleteService(id, orgID uuid.UUID) error {
	return s.serviceRepo.Delete(id, orgID)
}

// ALERT METHODS

type IngestAlertInput struct {
	ServiceName   string                 `json:"service_name" binding:"required"`
	Source        string                 `json:"source" binding:"required"`
	SourceAlertID string                 `json:"source_alert_id" `
	AlertType     string                 `json:"alert_type" binding:"required"`
	Severity      string                 `json:"severity" binding:"required"`
	Region        string                 `json:"region"`
	Payload       map[string]interface{} `json:"payload"`
	FiredAt       time.Time              `json:"fired_at"`
}

func (s *Service) IngestAlert(orgID uuid.UUID, input IngestAlertInput) (*models.Alert, error) {
	// normalize severity
	severity := normalizationSeverity(input.Severity)

	// lookup servie this alert belongs to
	// if service nofoudn creates it automatically

	service, err := s.serviceRepo.FindByName(orgID, input.ServiceName, "production")
	if err != nil {
		service = &models.Service{
			Base: models.Base{
				ID: uuid.New(),
			},
			OrgID:       orgID,
			Name:        input.ServiceName,
			Environment: "production",
			Metadata:    datatypes.JSON([]byte("{}")),
		}

		if createErr := s.serviceRepo.Create(service); createErr != nil {
			return nil, fmt.Errorf("failed to autocreate service: %w", createErr)
		}
	}

	// serlize payload to json
	payloadJSON, err := marshallPayload(input.Payload)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize payload: %w", err)
	}

	firedAt := time.Now()
	if !input.FiredAt.IsZero() {
		firedAt = input.FiredAt
	}

	serviceID := service.ID
	alert := &models.Alert{
		ID:            uuid.New(),
		OrgID:         orgID,
		ServiceID:     serviceID,
		Source:        input.Source,
		SourceAlertID: input.SourceAlertID,
		AlertType:     input.AlertType,
		Severity:      severity,
		Region:        input.Region,
		Payload:       payloadJSON,
		Status:        "open",
		FiredAt:       firedAt,
	}

	if err := s.alertRepo.Create(alert); err != nil {
		return nil, fmt.Errorf("failed to create alert: %w", err)
	}

	if s.engine != nil {
		s.engine.ProcessAlert(*alert)
	}

	return alert, nil
}

func (s *Service) ListAlerts(orgID uuid.UUID, status string, limit int) ([]models.Alert, error) {
	return s.alertRepo.FindByOrg(orgID, status, limit)
}

func (s *Service) ResolveAlert(id, orgID uuid.UUID) error {
	return s.alertRepo.Resolve(id, orgID)
}

// normaliztion map source specifi alert to uor internal alert format
func normalizationSeverity(raw string) string {
	switch raw {
	case "critical", "Critical", "CRITICAL", "P1", "SEV1":
		return "critical"
	case "high", "High", "HIGH", "P2", "SEV2", "ERROR", "Error", "error":
		return "high"
	case "medium", "Medium", "MEDIUM", "P3", "SEV3", "WARNING":
		return "medium"
	case "low", "Low", "LOW", "P4", "SEV4":
		return "low"
	default:
		return "low"
	}
}

func marshallPayload(payload map[string]interface{}) (datatypes.JSON, error) {
	if payload == nil {
		return datatypes.JSON([]byte("{}")), nil
	}

	b, err := json.Marshal(payload)

	if err != nil {
		return nil, err
	}

	return datatypes.JSON(b), nil
}
