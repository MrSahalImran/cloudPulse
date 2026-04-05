package ai

import (
	"context"

	"github.com/google/uuid"
)

type RCARequest struct {
	IncidentID  uuid.UUID
	OrgID       uuid.UUID
	AlertType   string
	ServiceName string
	Severity    string
	Region      string
	Payload     map[string]interface{}
}

type RCAResponse struct {
	RootCause      string
	RecommendedFix string
	Confidence     string
	TokensUsed     int
	ModelVersion   string
}

type Provider interface {
	GenerateRCA(ctx context.Context, request RCARequest) (*RCAResponse, error)
}
