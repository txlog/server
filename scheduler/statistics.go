package scheduler

import (
	"database/sql"
	"log/slog"
)

// updateStatistics refreshes the dashboard counters, each as the count for the
// last 30 days and its change against the 30 days before.
func updateStatistics(db *sql.DB) {
	slog.Info("Statistics: executing task...")
	countStat(db, "executions-30-days", `
		SELECT
		  COUNT(*) FILTER (WHERE executed_at >= NOW() - INTERVAL '30 days'),
		  COUNT(*) FILTER (WHERE executed_at < NOW() - INTERVAL '30 days')
		FROM executions
		WHERE executed_at >= NOW() - INTERVAL '60 days'`)
	countPackages(db, "installed-packages-30-days", "Install")
	countPackages(db, "upgraded-packages-30-days", "Upgrade")
	slog.Info("Statistics updated.")
}

func countPackages(db *sql.DB, name, action string) {
	countStat(db, name, `
		SELECT
		  COUNT(*) FILTER (WHERE t.begin_time >= NOW() - INTERVAL '30 days'),
		  COUNT(*) FILTER (WHERE t.begin_time < NOW() - INTERVAL '30 days')
		FROM transaction_items ti
		JOIN transactions t ON t.transaction_id = ti.transaction_id AND t.machine_id = ti.machine_id
		WHERE t.begin_time >= NOW() - INTERVAL '60 days'
		  AND ti.action = $1`, action)
}

// countStat stores, under name, the first count query returns together with
// its percentage change against the second. A previous period of zero leaves
// the percentage at zero. On error the stored row keeps its previous value.
func countStat(db *sql.DB, name, query string, args ...any) {
	var thisMonth, previousMonth int
	if err := db.QueryRow(query, args...).Scan(&thisMonth, &previousMonth); err != nil {
		slog.Error("Error querying statistics: " + err.Error())
		return
	}

	var percentage float64
	if previousMonth > 0 {
		percentage = float64(thisMonth-previousMonth) / float64(previousMonth) * 100
	}

	_, err := db.Exec(`
		INSERT INTO statistics (name, value, percentage, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (name) DO UPDATE
		SET value = $2, percentage = $3, updated_at = NOW()`,
		name, thisMonth, percentage)
	if err != nil {
		slog.Error("Error inserting statistics: " + err.Error())
	}
}
