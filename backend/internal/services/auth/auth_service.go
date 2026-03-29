package auth

import (
	"fmt"
	"strings"

	"github.com/MrSahalImran/cloudpulse/internal/models"
	"github.com/MrSahalImran/cloudpulse/internal/repository"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo         *repository.AuthRepository
	tokenService *TokenService
}

func NewService(repo *repository.AuthRepository, tokenService *TokenService) *Service {

	return &Service{
		repo:         repo,
		tokenService: tokenService,
	}
}

// register input is what the handler passes in after parsing the request body
type RegisterInput struct {
	FullName string `json:"full_name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	OrgName  string `json:"org_name" binding:"required"`
}

// AuthResult is what we return after successful login or register
type AuthResult struct {
	AccessToken  string              `json:"access_token"`
	RefreshToken string              `json:"refresh_token"`
	User         models.User         `json:"user"`
	Org          models.Organization `json:"org"`
}

func (s *Service) Register(input RegisterInput) (*AuthResult, error) {
	// hast the password bcyrpt cost 12

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)

	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// create org first
	org := models.Organization{
		Base: models.Base{ID: uuid.New()},
		Name: input.OrgName,
		Slug: slugify(input.OrgName),
	}

	if err := s.repo.CreateOrganization(&org); err != nil {
		return nil, fmt.Errorf("failed to create organization: %w", err)
	}

	// create user
	user := models.User{
		Base:         models.Base{ID: uuid.New()},
		Email:        strings.ToLower(input.Email),
		PasswordHash: string(hash),
		FullName:     input.FullName,
	}

	if err := s.repo.CreateUser(&user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// make them thw owner of the org

	membership := models.OrgMembership{
		ID:     uuid.New(),
		OrgID:  org.ID,
		UserID: user.ID,
		Role:   "owner",
	}

	if err := s.repo.CreateMembership(&membership); err != nil {
		return nil, fmt.Errorf("failed to create org membership: %w", err)
	}

	return s.issueToken(&user, org.ID, "owner")

}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (s *Service) Login(input LoginInput) (*AuthResult, error) {
	user, err := s.repo.FindUserByEmail(strings.ToLower(input.Email))
	if err != nil {
		return nil, fmt.Errorf("invalid credentials: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	var membership models.OrgMembership

	membership.OrgID = uuid.Nil

	// get user primary org

	orgID, role, err := s.getUserOrg(user.ID)

	if err != nil {
		return nil, fmt.Errorf("failed to get user organization: %w", err)
	}

	_ = membership

	return s.issueToken(user, orgID, role)

}

type RefreshInput struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (s *Service) Refresh(input RefreshInput) (*AuthResult, error) {
	hash := HashToken(input.RefreshToken)

	token, err := s.repo.FindRefreshToken(hash)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// delete odl toekn immmedaitely this is token rotation
	if err := s.repo.DeleteRefreshToken(hash); err != nil {
		return nil, fmt.Errorf("failed to rotate token: %w", err)
	}

	user, err := s.repo.FindUserByID(token.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	orgID, role, err := s.getUserOrg(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user's organization: %w", err)
	}

	return s.issueToken(user, orgID, role)
}

func (s *Service) Logout(refreshToken string) error {
	hash := HashToken(refreshToken)
	return s.repo.DeleteRefreshToken(hash)
}

// issue token create both token and save refresh toekn hash to db.
// used by register login and refresh

func (s *Service) issueToken(user *models.User, orgID uuid.UUID, role string) (*AuthResult, error) {

	accessToken, err := s.tokenService.GenerateAccessToken(user.ID, orgID, role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	rawRefresh, hashRefresh, expiresAt, err := s.tokenService.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	if err := s.repo.SaveRefreshToken(&models.RefreshToken{

		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: hashRefresh,
		ExpiresAt: expiresAt,
	}); err != nil {
		return nil, fmt.Errorf("failed to save refresh token: %w", err)
	}

	org, _ := s.repo.FindOrgByID(orgID)

	return &AuthResult{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		User:         *user,
		Org:          *org,
	}, nil
}

// getUserOrg return the primay org and role ofor a user
func (s *Service) getUserOrg(userID uuid.UUID) (uuid.UUID, string, error) {
	membership, err := s.repo.FindFirstMembership(userID)
	if err != nil {
		return uuid.Nil, "", err
	}

	return membership.OrgID, membership.Role, nil
}

// slugify converts a string "My Company Name" to "my-company-name"
func slugify(name string) string {
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")

	var result strings.Builder
	for _, r := range slug {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			result.WriteRune(r)
		}
	}
	return result.String()
}
