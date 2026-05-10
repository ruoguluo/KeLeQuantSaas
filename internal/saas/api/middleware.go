package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/auth"
)

// JWTMiddleware validates the Authorization Bearer token.
func JWTMiddleware(authSvc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid authorization header"})
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := authSvc.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set("userID", claims.UserID)
		c.Set("userRole", claims.Role)
		c.Next()
	}
}

// RoleGate checks if the current app_role is in the allowed list.
func RoleGate(appRole string, allowed ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, r := range allowed {
			if appRole == r {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden for role " + appRole})
	}
}

// GetUserID extracts the user ID from Gin context.
func GetUserID(c *gin.Context) uint {
	id, _ := c.Get("userID")
	if uid, ok := id.(uint); ok {
		return uid
	}
	return 0
}
