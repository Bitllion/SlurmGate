package middleware

import (
	"strings"

	"slurm-web/server/internal/pkg/jwt"
	"slurm-web/server/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

func Auth(jwtManager *jwt.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := ""
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
				tokenStr = parts[1]
			}
		}
		// Fallback: query param for WebSocket
		if tokenStr == "" {
			tokenStr = c.Query("token")
		}
		if tokenStr == "" {
			response.Unauthorized(c, "missing authorization")
			c.Abort()
			return
		}
		claims, err := jwtManager.ParseToken(tokenStr)
		if err != nil {
			response.Unauthorized(c, "invalid or expired token")
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		if role != "admin" {
			response.Forbidden(c, "admin access required")
			c.Abort()
			return
		}
		c.Next()
	}
}

// GetClaims extracts user info from context
func GetUserID(c *gin.Context) uint64 {
	id, _ := c.Get("user_id")
	if v, ok := id.(uint64); ok {
		return v
	}
	return 0
}

func GetUsername(c *gin.Context) string {
	name, _ := c.Get("username")
	if v, ok := name.(string); ok {
		return v
	}
	return ""
}

func GetRole(c *gin.Context) string {
	role, _ := c.Get("role")
	if v, ok := role.(string); ok {
		return v
	}
	return ""
}
