package middleware

import (
	"database/sql"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/auth"
)

// AuthMiddleware sends dashboard requests without a signed-in active user to
// /login, and puts the user in the context as "user". The API, the sign-in
// routes and static files pass through.
func AuthMiddleware(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		for _, prefix := range []string{"/v1/", "/health", "/auth/", "/images/", "/css/"} {
			if strings.HasPrefix(path, prefix) {
				c.Next()
				return
			}
		}
		if path == "/login" {
			c.Next()
			return
		}

		user, err := auth.SessionUser(c, db)
		if err != nil {
			slog.Error("Reading the session failed: " + err.Error())
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		if user == nil {
			if err := auth.EndSession(c, db); err != nil {
				slog.Error("Ending the session failed: " + err.Error())
			}
			c.Redirect(http.StatusTemporaryRedirect, "/login")
			c.Abort()
			return
		}
		c.Set("user", user)
		c.Next()
	}
}

// AdminMiddleware lets through only users with admin rights. It runs after
// AuthMiddleware, which has already required a signed-in user.
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := c.Value("user").(*auth.User)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		if !user.IsAdmin {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Admin privileges required"})
			return
		}
		c.Next()
	}
}
