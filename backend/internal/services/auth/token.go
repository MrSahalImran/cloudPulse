package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	OrgID  uuid.UUID `json:"org_id"`
	Role   string    `json:"role"`
	jwt.RegisteredClaims
}

type TokenService struct {
	secret           []byte
	accessTTLMinutes int
	refreshTTLDays   int
}

func NewTokenService(secret string, accessTTLMinutes, refreshTTLDays int) *TokenService {
	return &TokenService{
		secret:           []byte(secret),
		accessTTLMinutes: accessTTLMinutes,
		refreshTTLDays:   refreshTTLDays,
	}
}

// gnerateacesstoekn create a signed jwt with user + org contxt emebedded
func (t *TokenService) GenerateAccessToken(userID, orgID uuid.UUID, role string) (string, error) {
	claims := Claims{
		UserID: userID,
		OrgID:  orgID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(
				time.Duration(t.accessTTLMinutes) * time.Minute,
			)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
			Issuer:   "cloudpulse",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(t.secret)
	if err != nil {
		return "", fmt.Errorf("failed to sign access token: %w", err)
	}
	return signed, nil
}

// vlidateacess toekn parse and validate jwt string
// return the clain if valid error if expried or changed

func (t *TokenService) ValidateAccessToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {

		// verfiying the singing method is the same

		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return t.secret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)

	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

// generate refresh token create a random string.
// store the hash in db
func (t *TokenService) GenerateRefreshToken() (raw string, hash string, expiresAt time.Time, err error) {
	bytes := make([]byte, 32)

	if _, err = rand.Read(bytes); err != nil {
		return "", "", time.Time{}, fmt.Errorf("failed to generate random bytes: %w", err)
	}

	raw = hex.EncodeToString(bytes)
	hash = hashToken(raw)
	expiresAt = time.Now().Add(time.Duration(t.refreshTTLDays) * 24 * time.Hour)
	return raw, hash, expiresAt, nil
}

// HashToken is exported for use when validting incoming refresh toekns.
func HashToken(raw string) string {
	return hashToken(raw)
}

func hashToken(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}
