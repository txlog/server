package controllers

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/auth"
	"github.com/txlog/server/database"
	"github.com/txlog/server/models"
	"github.com/txlog/server/vulnerabilities"
)

// GetAdminIndex displays the admin panel. Only the user list is required; any
// other section that fails to load is shown empty.
func GetAdminIndex(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		users, err := auth.ListUsers(db)
		if err != nil {
			renderError(c, http.StatusInternalServerError, fmt.Errorf("failed to load users: %w", err))
			return
		}

		logged := func(what string, err error) {
			if err != nil {
				slog.Error("Failed to get " + what + ": " + err.Error())
			}
		}

		migrationStatus, err := database.Status(db)
		logged("migration status", err)
		apiKeys, err := auth.ListAPIKeys(db)
		logged("API keys", err)

		var staleAssets int
		err = db.QueryRow(`SELECT COUNT(*) FROM assets WHERE is_active AND ` + models.StaleAsset).Scan(&staleAssets)
		logged("inactive assets count", err)

		tm := models.NewTopologyManager(db)
		topologyPatterns, err := tm.ListPatterns()
		logged("topology patterns", err)
		environmentNames, err := tm.ListEnvironmentNames()
		logged("environment names", err)
		serviceNames, err := tm.ListServiceNames()
		logged("service names", err)

		render(c, "admin.html", gin.H{
			"users":               users,
			"migrations":          migrationStatus,
			"apiKeys":             apiKeys,
			"osvIsRunning":        vulnerabilities.IsUpdating(db),
			"inactiveAssetsCount": staleAssets,
			"topologyPatterns":    topologyPatterns,
			"environmentNames":    environmentNames,
			"serviceNames":        serviceNames,
		})
	}
}

// formInt reads an integer form field. On failure it answers 400 and returns
// false.
func formInt(c *gin.Context, field string) (int, bool) {
	id, err := strconv.Atoi(c.PostForm(field))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + field})
		return 0, false
	}
	return id, true
}

// adminDone answers an admin form: err as JSON with the given status, or a
// redirect to the admin panel, with flag set when the panel has a
// confirmation for it.
func adminDone(c *gin.Context, err error, status int, flag string) {
	if err != nil {
		slog.Error(c.Request.URL.Path + ": " + err.Error())
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	if flag != "" {
		flag = "?" + flag + "=1"
	}
	c.Redirect(http.StatusSeeOther, "/admin"+flag)
}

func PostAdminUpdateUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if id, ok := formInt(c, "user_id"); ok {
			err := auth.SetUserAccess(db, id, c.PostForm("is_active") == "on", c.PostForm("is_admin") == "on")
			adminDone(c, err, http.StatusInternalServerError, "")
		}
	}
}

func PostAdminDeleteUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if id, ok := formInt(c, "user_id"); ok {
			adminDone(c, auth.DeactivateUser(db, id), http.StatusInternalServerError, "")
		}
	}
}

func PostAdminRunMigrations(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := database.Migrate(db); err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}
		slog.Info("All pending migrations applied successfully via admin panel")
		c.Redirect(http.StatusSeeOther, "/admin?migration_success=1")
	}
}

// PostAdminRunOSVUpdate starts an OSV update in the background.
func PostAdminRunOSVUpdate(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		go vulnerabilities.Update(db)
		c.Redirect(http.StatusSeeOther, "/admin?osv_update_started=1")
	}
}

// PostAdminResetOSV discards the OSV data and rebuilds it in the background.
func PostAdminResetOSV(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := vulnerabilities.Reset(db); err != nil {
			renderError(c, http.StatusInternalServerError, fmt.Errorf("failed to reset vulnerabilities database: %w", err))
			return
		}
		go vulnerabilities.Update(db)
		c.Redirect(http.StatusSeeOther, "/admin?osv_reset_started=1")
	}
}

// PostAdminCreateAPIKey creates an API key and returns it as JSON; this is the
// only time the key is shown.
func PostAdminCreateAPIKey(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.PostForm("name")
		if len(name) < 3 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Name must be at least 3 characters"})
			return
		}

		var createdBy *int
		if user, ok := c.Value("user").(*auth.User); ok {
			createdBy = &user.ID
		}

		id, key, err := auth.CreateAPIKey(db, name, createdBy)
		if err != nil {
			slog.Error("Failed to create API key: " + err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create API key"})
			return
		}
		slog.Info(fmt.Sprintf("API key created: ID=%d, Name=%s", id, name))

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"id":      id,
			"name":    name,
			"key":     key,
			"message": "API key created successfully. Save this key now - it won't be shown again!",
		})
	}
}

func PostAdminRevokeAPIKey(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if id, ok := formInt(c, "key_id"); ok {
			adminDone(c, auth.RevokeAPIKey(db, id), http.StatusInternalServerError, "apikey_revoked")
		}
	}
}

func DeleteAdminAPIKey(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if id, ok := formInt(c, "key_id"); ok {
			adminDone(c, auth.DeleteAPIKey(db, id), http.StatusInternalServerError, "apikey_deleted")
		}
	}
}

// PostAdminCleanupInactiveAssets deletes every active asset that has not
// reported for 15 days, with all its data.
func PostAdminCleanupInactiveAssets(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		n, err := models.DeleteMachines(c.Request.Context(), db,
			`SELECT machine_id FROM assets WHERE is_active AND `+models.StaleAsset)
		if err != nil {
			renderError(c, http.StatusInternalServerError, fmt.Errorf("failed to clean up inactive assets: %w", err))
			return
		}
		slog.Info(fmt.Sprintf("Inactive assets cleanup completed: %d assets removed", n))
		c.Redirect(http.StatusSeeOther, "/admin?cleanup_success=1")
	}
}
