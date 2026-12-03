package middleware

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/auth"
)

// APIKeyMiddleware requires an API key, in X-API-Key or as a bearer token, on
// /v1. A browser with a signed-in session passes without one, so dashboard
// pages can call the API.
func APIKeyMiddleware(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		if key == "" {
			key, _ = strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		}

		if key == "" {
			user, err := auth.SessionUser(c, db)
			if err != nil {
				slog.Error("Reading the session failed: " + err.Error())
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error."})
				return
			}
			if user != nil {
				c.Next()
				return
			}
			slog.Warn("API request without API key from " + c.ClientIP())
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "API key required. Please provide X-API-Key header."})
			return
		}

		err := auth.CheckAPIKey(db, key)
		if errors.Is(err, auth.ErrInvalidAPIKey) {
			slog.Warn("API request with an invalid key from " + c.ClientIP())
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid API key."})
			return
		}
		if err != nil {
			slog.Error("Database error validating API key: " + err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error."})
			return
		}

		c.Next()
	}
}
