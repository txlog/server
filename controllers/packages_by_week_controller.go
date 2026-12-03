package controllers

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/models"
)

func GetPackagesByWeekIndex(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		graphData, err := getGraphData(c.Request.Context(), database)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		render(c, "packages_by_week.html", gin.H{
			"title":     "Packages",
			"graphData": graphData,
		})
	}
}

func getGraphData(ctx context.Context, database *sql.DB) ([]models.PackageProgression, error) {
	rows, err := database.QueryContext(ctx, `
    SELECT
      week,
      install,
      upgraded
    FROM (
      SELECT
        DATE_TRUNC('week', t.begin_time)::DATE AS week,
        COUNT(*) FILTER (WHERE ti.action = 'Install') AS install,
        COUNT(*) FILTER (WHERE ti.action = 'Upgraded') AS upgraded
      FROM
        transaction_items AS ti
      JOIN
        transactions AS t ON ti.transaction_id = t.transaction_id AND ti.machine_id = t.machine_id
      WHERE
        ti.action IN ('Install', 'Upgraded')
      GROUP BY
        week
      ORDER BY
        week DESC
      LIMIT 15
    ) AS recent_weeks
    ORDER BY
      week ASC;`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	progressions := []models.PackageProgression{}

	for rows.Next() {
		var progression = models.PackageProgression{}
		err := rows.Scan(
			&progression.Week,
			&progression.Install,
			&progression.Upgraded,
		)

		if err != nil {
			return nil, err
		}
		progressions = append(progressions, progression)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return progressions, nil
}

type MonthlyReportData struct {
	CSVContent string `json:"csv_content"`
	AssetCount int    `json:"asset_count"`
}

// GetPackagesByMonth returns the monthly package report as CSV, for the
// export on the progression page.
func GetPackagesByMonth(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		month, year, err := models.ParseReportMonth(c.Query("month"), c.Query("year"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx := c.Request.Context()
		updates, err := models.MonthlyPackageUpdates(ctx, database, month, year)
		if err != nil {
			slog.Error("Error getting monthly package data: " + err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching package data: " + err.Error()})
			return
		}
		assetCount, err := models.CountActiveAssets(ctx, database)
		if err != nil {
			slog.Error("Error getting total active assets: " + err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching asset count: " + err.Error()})
			return
		}

		var csv strings.Builder
		csv.WriteString("OS Version,Package RPM,Servers Affected,Total Updates\n")
		for _, u := range updates {
			fmt.Fprintf(&csv, "%s,%s,%d,%d\n", escapeCSVField(u.OSVersion), escapeCSVField(u.RPM()), u.Machines, u.Updates)
		}
		c.JSON(http.StatusOK, MonthlyReportData{CSVContent: csv.String(), AssetCount: assetCount})
	}
}

func escapeCSVField(field string) string {
	if strings.ContainsAny(field, ",\"\n") {
		return `"` + strings.ReplaceAll(field, `"`, `""`) + `"`
	}
	return field
}
