package vulnerabilities

import (
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/lib/pq"
	"github.com/txlog/server/models"
)

// updateScoreboards recomputes the scoreboard of every transaction that
// installed or removed one of the given builds.
func updateScoreboards(db *sql.DB, packages map[pkgKey]bool) {
	if len(packages) == 0 {
		slog.Info("Vulnerabilities: No packages were updated, skipping scoreboard recalculation.")
		return
	}
	slog.Info(fmt.Sprintf("Vulnerabilities: %d packages had vulnerability updates. Fetching affected transactions...", len(packages)))

	var names, versions, releases []string
	for k := range packages {
		names = append(names, k.Name)
		versions = append(versions, k.Version)
		releases = append(releases, k.Release)
	}

	rows, err := db.Query(`
		SELECT DISTINCT ti.transaction_id, ti.machine_id
		FROM transaction_items ti
		WHERE EXISTS (
			SELECT 1 FROM unnest($1::text[], $2::text[], $3::text[]) AS u(pkg, ver, rel)
			WHERE ti.package = u.pkg AND ti.version = u.ver AND COALESCE(ti.release, '') = u.rel
		)
	`, pq.Array(names), pq.Array(versions), pq.Array(releases))
	if err != nil {
		slog.Error("Failed to fetch affected transactions: " + err.Error())
		return
	}
	txIDs, machineIDs, err := readPairs(rows)
	if err != nil {
		slog.Error("Failed to read affected transactions: " + err.Error())
		return
	}

	total := len(txIDs)
	slog.Info(fmt.Sprintf("Vulnerabilities: %d affected transactions to process (incremental).", total))

	const chunkSize = 500
	for i := 0; i < total; i += chunkSize {
		end := min(i+chunkSize, total)
		slog.Info(fmt.Sprintf("Vulnerabilities: Processing batch %d to %d of %d (%.1f%%)...", i+1, end, total, float64(i)/float64(total)*100))
		if _, err := db.Exec(scoreboardSQL, pq.Array(txIDs[i:end]), pq.Array(machineIDs[i:end])); err != nil {
			slog.Error("Failed to update transaction scoreboards for batch: " + err.Error())
		}
	}
}

func readPairs(rows *sql.Rows) (txIDs, machineIDs []string, err error) {
	defer rows.Close()
	for rows.Next() {
		var txID, machineID string
		if err := rows.Scan(&txID, &machineID); err != nil {
			return nil, nil, err
		}
		txIDs = append(txIDs, txID)
		machineIDs = append(machineIDs, machineID)
	}
	return txIDs, machineIDs, rows.Err()
}

// scoreboardSQL counts, for each transaction in the batch, the advisories it
// fixed (a vulnerable build only removed) and introduced (one only installed).
var scoreboardSQL = `
WITH batch AS (
    SELECT unnest($1::text[])::integer AS transaction_id, unnest($2::text[]) AS machine_id
),
vuln_status AS (
    SELECT
        ti.transaction_id,
        ti.machine_id,
        pv.vulnerability_id,
        v.severity,
        v.cvss_score,
        bool_or(ti.action IN ` + models.InstallActions + `) AS installed,
        bool_or(ti.action IN ` + models.RemoveActions + `) AS removed
    FROM batch b
    JOIN transactions t ON t.transaction_id = b.transaction_id AND t.machine_id = b.machine_id
    JOIN assets a ON a.machine_id = t.machine_id AND a.hostname = t.hostname
    JOIN transaction_items ti ON ti.transaction_id = t.transaction_id AND ti.machine_id = t.machine_id
    JOIN package_vulnerabilities pv ON ` + ItemAdvisory + `
    JOIN vulnerabilities v ON v.id = pv.vulnerability_id
    WHERE ti.action IN ` + models.ChangeActions + `
    GROUP BY ti.transaction_id, ti.machine_id, pv.vulnerability_id, v.severity, v.cvss_score
),
transaction_summary AS (
    SELECT
        transaction_id,
        machine_id,
        COUNT(DISTINCT vulnerability_id) FILTER (WHERE removed AND NOT installed) AS total_fixed,
        COUNT(DISTINCT vulnerability_id) FILTER (WHERE removed AND NOT installed AND severity = 'CRITICAL') AS critical_fixed,
        COUNT(DISTINCT vulnerability_id) FILTER (WHERE removed AND NOT installed AND severity = 'HIGH') AS high_fixed,
        COUNT(DISTINCT vulnerability_id) FILTER (WHERE removed AND NOT installed AND severity = 'MEDIUM') AS medium_fixed,
        COUNT(DISTINCT vulnerability_id) FILTER (WHERE removed AND NOT installed AND severity = 'LOW') AS low_fixed,
        COALESCE(SUM(cvss_score) FILTER (WHERE removed AND NOT installed), 0) AS fixed_cvss,
        COUNT(DISTINCT vulnerability_id) FILTER (WHERE installed AND NOT removed) AS total_introduced,
        COUNT(DISTINCT vulnerability_id) FILTER (WHERE installed AND NOT removed AND severity = 'CRITICAL') AS critical_introduced,
        COUNT(DISTINCT vulnerability_id) FILTER (WHERE installed AND NOT removed AND severity = 'HIGH') AS high_introduced,
        COUNT(DISTINCT vulnerability_id) FILTER (WHERE installed AND NOT removed AND severity = 'MEDIUM') AS medium_introduced,
        COUNT(DISTINCT vulnerability_id) FILTER (WHERE installed AND NOT removed AND severity = 'LOW') AS low_introduced,
        COALESCE(SUM(cvss_score) FILTER (WHERE installed AND NOT removed), 0) AS introduced_cvss
    FROM vuln_status
    GROUP BY transaction_id, machine_id
)
UPDATE transactions t
SET
    vulns_fixed = s.total_fixed,
    vulns_introduced = s.total_introduced,
    critical_vulns_fixed = s.critical_fixed,
    critical_vulns_introduced = s.critical_introduced,
    high_vulns_fixed = s.high_fixed,
    high_vulns_introduced = s.high_introduced,
    medium_vulns_fixed = s.medium_fixed,
    medium_vulns_introduced = s.medium_introduced,
    low_vulns_fixed = s.low_fixed,
    low_vulns_introduced = s.low_introduced,
    risk_score_mitigated = s.fixed_cvss - s.introduced_cvss,
    is_security_patch = s.total_fixed > 0
FROM transaction_summary s
WHERE t.transaction_id = s.transaction_id
  AND t.machine_id = s.machine_id`
