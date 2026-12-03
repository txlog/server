package v1

import (
	"database/sql"
	"net/http"

	"github.com/txlog/server/models"

	"github.com/gin-gonic/gin"
)

// GetAssetsUsingPackageVersion Get assets that are using a specific package version
//
//	@summary		Get assets that are using a specific package version
//	@description	Get assets that are using a specific package version
//	@tags			packages
//	@produce		json
//	@param			name	path	string	true	"Package name"
//	@param			version	path	string	true	"Package version"
//	@param			release	path	string	true	"Package release"
//	@success		200		{array}	models.AssetInfo
//	@router			/v1/packages/{name}/{version}/{release}/assets [get]
func GetAssetsUsingPackageVersion(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var pkg models.Package
		if err := c.ShouldBindUri(&pkg); err != nil {
			c.JSON(400, gin.H{"msg": err.Error()})
			return
		}

		// The latest event of this exact build on each machine tells whether it
		// is installed there; installonly packages such as the kernel keep
		// several builds at once. The CVE exposure query follows the same rule.
		query := `
SELECT a.hostname, a.machine_id
FROM public.assets AS a
JOIN LATERAL (
  SELECT ti.action IN ` + models.InstallActions + ` AS installed
  FROM public.transaction_items AS ti
  WHERE ti.machine_id = a.machine_id
    AND ti.package = $1 AND ti.version = $2 AND ti.release = $3
    AND ti.action IN ` + models.ChangeActions + `
  ORDER BY ti.transaction_id DESC, installed DESC
  LIMIT 1
) AS last_event ON last_event.installed
WHERE a.is_active
ORDER BY a.hostname ASC;`

		rows, err := database.QueryContext(c.Request.Context(), query, pkg.Name, pkg.Version, pkg.Release)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query database"})
			return
		}
		defer rows.Close()

		assets := []models.AssetInfo{}
		for rows.Next() {
			var asset models.AssetInfo
			if err := rows.Scan(&asset.Hostname, &asset.MachineID); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan row"})
				return
			}
			assets = append(assets, asset)
		}

		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error iterating rows"})
			return
		}

		c.JSON(http.StatusOK, assets)
	}
}
