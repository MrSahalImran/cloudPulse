package ai

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"

	"github.com/MrSahalImran/cloudpulse/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RCAService struct {
	provider Provider
	db       *gorm.DB
}

func NewRCAService(provider Provider, db *gorm.DB) *RCAService {
	return &RCAService{
		provider: provider,
		db:       db,
	}
}

func (s *RCAService) GenerateAndStore(ctx context.Context, incident models.Incident, alert models.Alert) (*models.RCAAnalysis, error) {
	// build ther reqeust form th incident andf irst alert

	payload := make(map[string]interface{})
	_ = json.Unmarshal(alert.Payload, &payload)

	req := RCARequest{
		IncidentID:  incident.ID,
		OrgID:       incident.OrgID,
		AlertType:   alert.AlertType,
		ServiceName: alert.Source,
		Severity:    alert.Severity,
		Region:      alert.Region,
		Payload:     payload,
	}

	resp, err := s.provider.GenerateRCA(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to generate RCA: %w", err)
	}

	// hash the prmpt for deguingin
	promptHash := fmt.Sprintf("%x", md5.Sum([]byte(req.AlertType+req.ServiceName)))

	// store the result
	analysis := &models.RCAAnalysis{
		ID:             uuid.New(),
		OrgID:          incident.OrgID,
		IncidentID:     incident.ID,
		ModelVersion:   resp.ModelVersion,
		PromptHash:     promptHash,
		RootCause:      resp.RootCause,
		RecommendedFix: resp.RecommendedFix,
		Confidence:     resp.Confidence,
		TokensUsed:     resp.TokensUsed,
	}

	if err := s.db.Create(analysis).Error; err != nil {
		return nil, fmt.Errorf("failed to store RCA analysis: %w", err)
	}

	return analysis, nil
}

// returnl most recentRCa for incident
func (s *RCAService) GetLatestForIncident(incidentID, orgID uuid.UUID) (*models.RCAAnalysis, error) {
	var analysis models.RCAAnalysis
	err := s.db.Where("incident_id = ? AND org_id = ?", incidentID, orgID).
		Order("generated_at DESC").
		First(&analysis).Error
	if err != nil {
		return nil, fmt.Errorf("no RCA found for incident: %w", err)
	}
	return &analysis, nil
}
