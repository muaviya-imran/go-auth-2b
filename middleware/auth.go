package middleware

import (
	"go-auth/services"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	jwtService     *services.JWTService
	sessionService *services.SessionService
}

func NewAuthMiddleware(jwtService *services.JWTService, sessionService *services.SessionService) *AuthMiddleware {
	return &AuthMiddleware{
		jwtService:     jwtService,
		sessionService: sessionService,
	}
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Bearer token required"})
			c.Abort()
			return
		}

		claims, err := m.jwtService.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Verify session is still valid
		session, err := m.sessionService.GetSessionByToken(claims.SessionToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Session expired or invalid"})
			c.Abort()
			return
		}

		// Set user context
		c.Set("user_id", claims.UserID)
		c.Set("session_token", claims.SessionToken)
		c.Set("auth_method", claims.AuthMethod)
		c.Set("is_authenticated", session.IsAuthenticated)
		c.Set("profile_complete", session.ProfileComplete)

		c.Next()
	}
}

func (m *AuthMiddleware) RequireAuthenticated() gin.HandlerFunc {
	return func(c *gin.Context) {
		m.RequireAuth()(c)
		if c.IsAborted() {
			return
		}

		isAuthenticated, exists := c.Get("is_authenticated")
		if !exists || !isAuthenticated.(bool) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func (m *AuthMiddleware) RequireProfileComplete() gin.HandlerFunc {
	return func(c *gin.Context) {
		m.RequireAuthenticated()(c)
		if c.IsAborted() {
			return
		}

		profileComplete, exists := c.Get("profile_complete")
		if !exists || !profileComplete.(bool) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Complete profile required"})
			c.Abort()
			return
		}

		c.Next()
	}
}
