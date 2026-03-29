package repository

import (
	"fmt"
	"time"

	"github.com/MrSahalImran/cloudpulse/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) CreateOrganization(org *models.Organization) error {
	if err := r.db.Create(org).Error; err != nil {
		return fmt.Errorf("failed to create organization: %w", err)
	}
	return nil
}

func (r *AuthRepository) CreateUser(user *models.User) error {
	if err := r.db.Create(user).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

func (r *AuthRepository) CreateMembership(membership *models.OrgMembership) error {
	if err := r.db.Create(membership).Error; err != nil {
		return fmt.Errorf("failed to create org membership: %w", err)
	}
	return nil
}

func (r *AuthRepository) FindUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, fmt.Errorf("failed to find user by email: %w", err)
	}

	return &user, nil
}

func (r *AuthRepository) FindUserByID(id uuid.UUID) (*models.User, error) {
	var user models.User

	if err := r.db.First(&user, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return &user, nil
}

func (r *AuthRepository) FindMembership(userID, orgID uuid.UUID) (*models.OrgMembership, error) {

	var membership models.OrgMembership

	err := r.db.Where("user_id = ? AND org_id = ?", userID, orgID).First(&membership).Error

	if err != nil {
		return nil, fmt.Errorf("membership not found: %w", err)
	}

	return &membership, nil
}

func (r *AuthRepository) SaveRefreshToken(token *models.RefreshToken) error {
	if err := r.db.Create(token).Error; err != nil {
		return fmt.Errorf("failed to save refresh token: %w", err)
	}

	return nil
}

func (r *AuthRepository) FindRefreshToken(hash string) (*models.RefreshToken, error) {
	var token models.RefreshToken

	err := r.db.Where("token_hash = ? AND expires_at > ?", hash, time.Now()).First(&token).Error

	if err != nil {
		return nil, fmt.Errorf("refresh token not found or expired: %w", err)
	}

	return &token, nil
}

func (r *AuthRepository) DeleteRefreshToken(hash string) error {
	return r.db.Where("token_hash = ?", hash).Delete(&models.RefreshToken{}).Error
}

func (r *AuthRepository) DeleteAllRefreshTokens(userID uuid.UUID) error {
	return r.db.Where("user_id = ?", userID).Delete(&models.RefreshToken{}).Error
}

func (r *AuthRepository) FindOrgByID(id uuid.UUID) (*models.Organization, error) {
	var org models.Organization
	if err := r.db.First(&org, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("organization not found: %w", err)
	}
	return &org, nil
}

func (r *AuthRepository) FindFirstMembership(userID uuid.UUID) (*models.OrgMembership, error) {
	var membership models.OrgMembership
	err := r.db.Where("user_id = ?", userID).First(&membership).Error
	if err != nil {
		return nil, fmt.Errorf("no membership found: %w", err)
	}
	return &membership, nil
}
