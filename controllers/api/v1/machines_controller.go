package v1

import (
	"database/sql"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/models"
)

// GetMachines queries the database for unique machines based on hostname,
// filtering by OS and agent version if provided.
//
//	@Summary		List machine IDs
//	@Description	List machine IDs
//	@Tags			assets
//	@Accept			json
//	@Produce		json
//	@Param			os				query		string	false	"Operating System; empty for assets that never reported one"
//	@Param			agent_version	query		string	false	"Agent Version; empty for assets that never reported one"
//	@Success		200				{array}		models.AssetInfo
//	@Failure		500				{object}	map[string]string	"Database error"
//	@Security		ApiKeyAuth
//	@Router			/v1/machines [get]
func GetMachines(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := `SELECT ` + assetInfoColumns + ` FROM assets WHERE is_active`
		var params []any
		// A parameter given empty selects the assets that never reported it.
		for _, column := range []string{"os", "agent_version"} {
			value, given := c.GetQuery(column)
			switch {
			case !given:
			case value == "":
				query += ` AND COALESCE(` + column + `, '') = ''`
			default:
				params = append(params, value)
				query += ` AND ` + column + ` = $` + strconv.Itoa(len(params))
			}
		}

		respondAssets(c, database, query+" ORDER BY hostname", params...)
	}
}

// GetAssetsRequiringRestart queries the database for assets that require a restart
//
//	@Summary		List assets requiring restart
//	@Description	This endpoint retrieves assets that have the latest execution data indicating a restart is required.
//	@Tags			assets
//	@Accept			json
//	@Produce		json
//	@Success		200	{array}		models.AssetInfo
//	@Failure		500	{object}	map[string]string	"Database error"
//	@Security		ApiKeyAuth
//	@Router			/v1/assets/requiring-restart [get]
func GetAssetsRequiringRestart(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		respondAssets(c, database, `
			SELECT `+assetInfoColumns+` FROM assets
			WHERE is_active AND needs_restarting IS TRUE
			ORDER BY hostname`)
	}
}

func GetMachineIDs(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		hostname := c.Query("hostname")

		if hostname == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, "hostname is required")
			return
		}

		respondAssets(c, database, `
			SELECT `+assetInfoColumns+` FROM assets
			WHERE hostname = $1
			ORDER BY last_seen DESC`, hostname)
	}
}

const assetInfoColumns = `hostname, machine_id, first_seen`

// respondAssets answers with the assets query selects with assetInfoColumns.
func respondAssets(c *gin.Context, database *sql.DB, query string, args ...any) {
	rows, err := database.QueryContext(c.Request.Context(), query, args...)
	if err != nil {
		slog.Error("Error querying assets: " + err.Error())
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}
	defer rows.Close()

	assets := []models.AssetInfo{}
	for rows.Next() {
		var asset models.AssetInfo
		if err := rows.Scan(&asset.Hostname, &asset.MachineID, &asset.FirstSeen); err != nil {
			slog.Error("Error iterating assets: " + err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		assets = append(assets, asset)
	}
	if err := rows.Err(); err != nil {
		slog.Error("Error iterating assets: " + err.Error())
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, assets)
}
