package controllers

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/models"
	"golang.org/x/sync/errgroup"
)

type OSStats struct {
	OS          string
	NumMachines int
}

type AgentStats struct {
	AgentVersion string
	NumMachines  int
}

type DuplicatedAsset struct {
	Hostname    string
	NumMachines int
}

type UpdatedPackage struct {
	Package              string
	TotalUpdates         int
	DistinctHostsUpdated int
}

// GetRootIndex shows the dashboard.
func GetRootIndex(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			statistics           map[string]models.Statistic
			totalActiveAssets    int
			assetsByOS           []OSStats
			assetsByAgentVersion []AgentStats
			duplicatedAssets     []DuplicatedAsset
			mostUpdatedPackages  []UpdatedPackage
		)

		g, ctx := errgroup.WithContext(c.Request.Context())

		g.Go(func() error {
			var err error
			statistics, err = getStatistics(ctx, database)
			return err
		})

		g.Go(func() error {
			var err error
			totalActiveAssets, err = models.CountActiveAssets(ctx, database)
			return err
		})

		g.Go(func() error {
			var err error
			assetsByOS, err = getAssetsByOS(ctx, database)
			return err
		})

		g.Go(func() error {
			var err error
			assetsByAgentVersion, err = getAssetsByAgentVersion(ctx, database)
			return err
		})

		g.Go(func() error {
			var err error
			duplicatedAssets, err = getDuplicatedAssets(ctx, database)
			return err
		})

		g.Go(func() error {
			var err error
			mostUpdatedPackages, err = getMostUpdatedPackages(ctx, database)
			return err
		})

		if err := g.Wait(); err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		render(c, "index.html", gin.H{
			"title":                "Transaction Overview",
			"statistics":           statistics,
			"totalActiveAssets":    totalActiveAssets,
			"assetsByOS":           assetsByOS,
			"assetsByAgentVersion": assetsByAgentVersion,
			"duplicatedAssets":     duplicatedAssets,
			"mostUpdatedPackages":  mostUpdatedPackages,
		})
	}
}

// getStatistics returns the statistics the scheduler stores, keyed by name.
func getStatistics(ctx context.Context, database *sql.DB) (map[string]models.Statistic, error) {
	rows, err := database.QueryContext(ctx, `SELECT name, value, percentage FROM statistics`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	statistics := map[string]models.Statistic{}

	for rows.Next() {
		var statistic models.Statistic
		if err := rows.Scan(&statistic.Name, &statistic.Value, &statistic.Percentage); err != nil {
			return nil, err
		}
		statistics[statistic.Name] = statistic
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return statistics, nil
}

// getAssetsByOS counts active hostnames per operating system.
func getAssetsByOS(ctx context.Context, database *sql.DB) ([]OSStats, error) {
	rows, err := database.QueryContext(ctx, `
   SELECT
    COALESCE(os, '') AS os,
    COUNT(DISTINCT hostname) AS num_machines
  FROM assets
  WHERE is_active = TRUE
  GROUP BY COALESCE(os, '')
  ORDER BY num_machines DESC;`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assetsByOS := []OSStats{}
	for rows.Next() {
		var stat OSStats
		if err := rows.Scan(&stat.OS, &stat.NumMachines); err != nil {
			return nil, err
		}
		assetsByOS = append(assetsByOS, stat)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return assetsByOS, nil
}

// getAssetsByAgentVersion counts active hostnames per agent version.
func getAssetsByAgentVersion(ctx context.Context, database *sql.DB) ([]AgentStats, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT COALESCE(agent_version, ''), COUNT(DISTINCT hostname) AS num_machines
		FROM assets
		WHERE is_active = TRUE
		GROUP BY COALESCE(agent_version, '')
		ORDER BY num_machines DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := []AgentStats{}
	for rows.Next() {
		var stat AgentStats
		if err := rows.Scan(&stat.AgentVersion, &stat.NumMachines); err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}
	return stats, rows.Err()
}

// getDuplicatedAssets lists hostnames that moved to another machine ID in the
// last 30 days, with how many machine IDs each has had.
func getDuplicatedAssets(ctx context.Context, database *sql.DB) ([]DuplicatedAsset, error) {
	rows, err := database.QueryContext(ctx, `
  SELECT
    hostname,
    COUNT(*) as num_machines
  FROM assets
  WHERE hostname IN (
    SELECT hostname
    FROM assets
    WHERE is_active = FALSE
    AND deactivated_at >= CURRENT_DATE - INTERVAL '30 day'
  )
  GROUP BY hostname
  ORDER BY num_machines DESC;`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	duplicatedAssets := []DuplicatedAsset{}
	for rows.Next() {
		var asset DuplicatedAsset
		if err := rows.Scan(&asset.Hostname, &asset.NumMachines); err != nil {
			return nil, err
		}
		duplicatedAssets = append(duplicatedAssets, asset)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return duplicatedAssets, nil
}

// getMostUpdatedPackages lists the 10 packages upgraded most often in the last
// 30 days on active assets.
func getMostUpdatedPackages(ctx context.Context, database *sql.DB) ([]UpdatedPackage, error) {
	rows, err := database.QueryContext(ctx, `
  SELECT
    ti.package,
    COUNT(*) AS total_updates,
    COUNT(DISTINCT t.hostname) AS distinct_hosts_updated
  FROM
      public.transaction_items AS ti
  JOIN
      public.transactions AS t ON ti.transaction_id = t.transaction_id AND ti.machine_id = t.machine_id
  WHERE
      ti.action = 'Upgrade'
      AND t.end_time >= NOW() - INTERVAL '30 days'
      AND EXISTS (
          SELECT 1 FROM public.assets a WHERE a.hostname = t.hostname AND a.is_active = TRUE
      )
  GROUP BY
      ti.package
  ORDER BY
      total_updates DESC
  LIMIT 10;`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	updatedPackages := []UpdatedPackage{}
	for rows.Next() {
		var updatedPackage UpdatedPackage
		if err := rows.Scan(&updatedPackage.Package, &updatedPackage.TotalUpdates, &updatedPackage.DistinctHostsUpdated); err != nil {
			return nil, err
		}
		updatedPackages = append(updatedPackages, updatedPackage)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return updatedPackages, nil
}
