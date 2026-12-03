package scheduler

import (
	"cmp"
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mileusna/crontab"
	"github.com/txlog/server/database"
	"github.com/txlog/server/version"
	"github.com/txlog/server/vulnerabilities"
)

// defaults holds the value of each CRON_* variable that is not set.
var defaults = map[string]string{
	"CRON_RETENTION_DAYS":       "7",
	"CRON_RETENTION_EXPRESSION": "0 2 * * *",
	"CRON_STATS_EXPRESSION":     "0 * * * *",
	"CRON_OSV_EXPRESSION":       "0 4 * * *",
}

// Setting returns the value in effect for a CRON_* variable.
func Setting(name string) string {
	return cmp.Or(os.Getenv(name), defaults[name])
}

// StartScheduler registers the periodic jobs and runs the ones the dashboard
// needs right away. Each job that touches the database runs under an advisory
// lock, so several replicas can share one database.
func StartScheduler(db *sql.DB) {
	ctab := crontab.New()
	ctab.MustAddJob(Setting("CRON_RETENTION_EXPRESSION"), func() { database.WithLock(db, "retention-days", func() { housekeep(db) }) })
	ctab.MustAddJob(Setting("CRON_STATS_EXPRESSION"), func() { database.WithLock(db, "stats", func() { updateStatistics(db) }) })
	ctab.MustAddJob("0 * * * *", latestVersionJob)
	ctab.MustAddJob("*/5 * * * *", func() { refreshMaterializedViews(db) })
	ctab.MustAddJob(Setting("CRON_OSV_EXPRESSION"), func() { vulnerabilities.Update(db) })

	latestVersionJob()
	refreshMaterializedViews(db)
	slog.Info("Scheduler: started.")
}

func latestVersionJob() {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get("https://txlog.rda.run/server/version")
	if err != nil {
		slog.Error("Error fetching latest version: " + err.Error())
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		slog.Error("Error fetching latest version: " + resp.Status)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Error("Error reading response body: " + err.Error())
		return
	}

	latest := strings.TrimSpace(string(body))
	version.SetLatest(latest)
	slog.Info("Latest version updated: " + latest)
}

// refreshMaterializedViews keeps mv_package_listing, which /packages reads,
// at most five minutes behind transaction_items.
func refreshMaterializedViews(db *sql.DB) {
	database.WithLock(db, "refresh-materialized-views", func() {
		if _, err := db.Exec(`REFRESH MATERIALIZED VIEW CONCURRENTLY mv_package_listing`); err != nil {
			slog.Error("Could not refresh mv_package_listing: " + err.Error())
		}
	})
}

// housekeep deletes executions older than CRON_RETENTION_DAYS (a value that
// is not a whole number keeps every execution), and the transactions of assets
// inactive for more than 90 days.
func housekeep(db *sql.DB) {
	slog.Info("Housekeeping: executing task...")

	retentionDays := Setting("CRON_RETENTION_DAYS")
	if days, err := strconv.Atoi(retentionDays); err != nil || days < 0 {
		slog.Warn("Housekeeping: CRON_RETENTION_DAYS=" + retentionDays + " is not a whole number; executions are kept.")
	} else if _, err := db.Exec("DELETE FROM executions WHERE executed_at < NOW() - make_interval(days => $1)", days); err != nil {
		slog.Error("Error deleting executions past the retention period: " + err.Error())
	} else {
		slog.Info("Housekeeping: executions older than " + retentionDays + " days are deleted.")
	}

	for _, table := range []string{"transaction_items", "transactions"} {
		_, err := db.Exec(`
			DELETE FROM ` + table + ` x
			WHERE NOT EXISTS (
				SELECT 1 FROM assets a
				WHERE a.machine_id = x.machine_id AND a.is_active = TRUE
			)
			AND x.machine_id IN (
				SELECT machine_id FROM assets WHERE is_active = FALSE AND deactivated_at < NOW() - INTERVAL '90 days'
			)`)
		if err != nil {
			slog.Error("Housekeeping: error cleaning orphan " + table + ": " + err.Error())
		}
	}
}
