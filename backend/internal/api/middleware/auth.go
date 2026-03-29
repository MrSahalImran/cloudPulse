package middleware

import (
	"net/http"
	"strings"

	"github.com/MrSahalImran/cloudpulse/internal/services/auth"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	ContextUserID = "userID"
	ContextOrgID  = "orgID"
	ContextRole   = "role"
)

// validate th jwt on every protectd route.
// if valid injects userid orgid and role in gin context.
// handlers downstream read thse withou touching db.
func RequireAuth(tokenService *auth.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authorization header required",
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authorization header format must be: Bearer <token>",
			})
			return
		}
		claims, err := tokenService.ValidateAccessToken(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired token",
			})
			return
		}

		// injecting into context handler read from this
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextOrgID, claims.OrgID)
		c.Set(ContextRole, claims.Role)

		c.Next()

	}
}

func GetUserID(c *gin.Context) uuid.UUID {
	return c.MustGet(ContextUserID).(uuid.UUID)
}

func GetOrgID(c *gin.Context) uuid.UUID {
	return c.MustGet(ContextOrgID).(uuid.UUID)
}

func GetRole(c *gin.Context) string {
	return c.MustGet(ContextRole).(string)
}
