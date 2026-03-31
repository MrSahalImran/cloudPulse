package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// base fields shared by every model
type Base struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Organization struct {
	Base
	Name string `gorm:"not null"          json:"name"`
	Slug string `gorm:"unique;not null"   json:"slug"`
	Plan string `gorm:"default:'free'"    json:"plan"`

	// Associations
	Members []OrgMembership `gorm:"foreignKey:OrgID" json:"-"`
}

type User struct {
	Base
	Email        string `gorm:"unique;not null" json:"email"`
	PasswordHash string `gorm:"not null"        json:"-"`
	FullName     string `json:"full_name"`

	// Associations
	Memberships []OrgMembership `gorm:"foreignKey:UserID" json:"-"`
}

type OrgMembership struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrgID     uuid.UUID `gorm:"type:uuid;not null"                             json:"org_id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"                             json:"user_id"`
	Role      string    `gorm:"default:'member'"                               json:"role"`
	CreatedAt time.Time `json:"created_at"`

	// Associations
	Org  Organization `gorm:"foreignKey:OrgID"  json:"-"`
	User User         `gorm:"foreignKey:UserID" json:"-"`
}

type RefreshToken struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"-"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"                             json:"-"`
	TokenHash string    `gorm:"unique;not null"                                json:"-"`
	ExpiresAt time.Time `json:"-"`
	CreatedAt time.Time `json:"-"`
}

type Service struct {
	Base

	OrgID       uuid.UUID `gorm:"type:uuid;not null" json:"org_id"`
	Name        string    `gorm:"not null" json:"name"`
	Environment string    `gorm:"default:'production'" json:"environment"`

	Metadata  datatypes.JSON `gorm:"default:'{}'" json:"metadata"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type Alert struct {
	ID            uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrgID         uuid.UUID      `gorm:"type:uuid;not null" json:"org_id"`
	ServiceID     uuid.UUID      `gorm:"type:uuid;not null" json:"service_id"`
	Source        string         `gorm:"not null" json:"source"`
	SourceAlertID string         `json:"source_alert_id"`
	AlertType     string         `gorm:"not null" json:"alert_type"`
	Severity      string         `gorm:"not null" json:"severity"`
	Region        string         `json:"region"`
	Payload       datatypes.JSON `gorm:"default:'{}'" json:"payload"`
	Status        string         `gorm:"default:'open'" json:"status"`
	FiredAt       time.Time      `gorm:"not null" json:"fired_at"`
	ResolvedAt    *time.Time     `json:"resolved_at"`
	CreatedAt     time.Time      `json:"created_at"`
}

// tablename overrides and must match migration table names exactly
func (Organization) TableName() string  { return "organizations" }
func (User) TableName() string          { return "users" }
func (OrgMembership) TableName() string { return "org_memberships" }
func (RefreshToken) TableName() string  { return "refresh_tokens" }
func (Service) TableName() string       { return "services" }
func (Alert) TableName() string         { return "alerts" }
