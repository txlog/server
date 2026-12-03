package vulnerabilities

import (
	"database/sql"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/lib/pq"
	"github.com/txlog/server/database"
	"github.com/txlog/server/models"
)

const lockName = "vulnerabilities"

// Update refreshes the OSV data and the transaction scoreboards it feeds. Only
// one instance runs it at a time; a call while another holds the lock does
// nothing.
func Update(db *sql.DB) {
	database.WithLock(db, lockName, func() { update(db) })
}

// IsUpdating reports whether any instance is running Update.
func IsUpdating(db *sql.DB) bool {
	return database.IsLocked(db, lockName)
}

// Reset forgets every advisory and zeroes every transaction scoreboard, so the
// next Update rebuilds them from scratch.
func Reset(db *sql.DB) error {
	_, err := db.Exec(`
		SET lock_timeout = '2s';
		TRUNCATE TABLE vulnerabilities CASCADE;
		UPDATE transactions SET
			vulns_fixed = 0, vulns_introduced = 0,
			critical_vulns_fixed = 0, critical_vulns_introduced = 0,
			high_vulns_fixed = 0, high_vulns_introduced = 0,
			medium_vulns_fixed = 0, medium_vulns_introduced = 0,
			low_vulns_fixed = 0, low_vulns_introduced = 0,
			risk_score_mitigated = 0, is_security_patch = false;
		SET lock_timeout = DEFAULT;
	`)
	return err
}

type pkgKey struct {
	Name    string
	Version string
	Release string
}

type ecoPkg struct {
	pkgKey
	Ecosystem string
}

type vulnRecord struct {
	ID          string
	Summary     string
	Details     string
	Severity    string
	CVSSScore   float64
	ModifiedAt  *time.Time
	PublishedAt *time.Time
	Upstream    []string
}

type pvRecord struct {
	ecoPkg
	VulnerabilityID string
}

func update(db *sql.DB) {
	slog.Info("Vulnerabilities: executing update task...")

	packages, err := installedPackages(db)
	if err != nil {
		slog.Error("Vulnerabilities: " + err.Error())
		return
	}
	slog.Info(fmt.Sprintf("Vulnerabilities: found %d discrete package/ecosystem pairs to check.", len(packages)))

	details := make(map[string]*osvVuln)
	updated := make(map[pkgKey]bool)
	failedBatches := 0

	const chunkSize = 500
	for i := 0; i < len(packages); i += chunkSize {
		chunk := packages[i:min(i+chunkSize, len(packages))]
		slog.Info(fmt.Sprintf("Vulnerabilities: fetching %d to %d of %d...", i+1, i+len(chunk), len(packages)))

		queries := make([]osvQuery, 0, len(chunk))
		for _, p := range chunk {
			version := p.Version
			if p.Release != "" {
				version += "-" + p.Release
			}
			queries = append(queries, osvQuery{Package: osvPackage{Name: p.Name, Ecosystem: p.Ecosystem}, Version: version})
		}

		resp, err := fetchOSVBatch(queries)
		if err != nil {
			slog.Error("Vulnerabilities fetch error: " + err.Error())
			failedBatches++
			continue
		}

		var missing []string
		for _, result := range resp.Results {
			for _, v := range result.Vulns {
				if _, ok := details[v.ID]; !ok {
					details[v.ID] = nil
					missing = append(missing, v.ID)
				}
			}
		}
		fetchDetails(missing, details)

		// A record built from the batch answer alone (OSV did not return the
		// details) only fills in an advisory the database does not have yet.
		vulnBatch := make(map[string]vulnRecord)
		stubs := make(map[string]vulnRecord)
		var pvBatch []pvRecord
		for j, result := range resp.Results {
			for _, batchVuln := range result.Vulns {
				vuln, batch := details[batchVuln.ID], vulnBatch
				if vuln == nil {
					vuln, batch = &batchVuln, stubs
				}
				severity, cvssScore := vuln.severityAndScore()
				rec := vulnRecord{
					ID:        vuln.ID,
					Summary:   vuln.Summary,
					Details:   vuln.Details,
					Severity:  severity,
					CVSSScore: cvssScore,
					Upstream:  vuln.Upstream,
				}
				if !vuln.ModifiedAt.IsZero() {
					rec.ModifiedAt = &vuln.ModifiedAt
				}
				if !vuln.Published.IsZero() {
					rec.PublishedAt = &vuln.Published
				}
				batch[vuln.ID] = rec

				pvBatch = append(pvBatch, pvRecord{ecoPkg: chunk[j], VulnerabilityID: vuln.ID})
				updated[chunk[j].pkgKey] = true
			}
		}

		upsertVulnerabilities(db, vulnBatch, true)
		upsertVulnerabilities(db, stubs, false)
		upsertPackageVulnerabilities(db, pvBatch)
	}

	slog.Info("Vulnerabilities downloaded. Proceeding to calculate transaction scoreboards...")
	updateScoreboards(db, updated)
	if failedBatches > 0 {
		slog.Warn(fmt.Sprintf("Vulnerabilities: update finished, but %d of %d batches could not be fetched.",
			failedBatches, (len(packages)+chunkSize-1)/chunkSize))
		return
	}
	slog.Info("Vulnerabilities and transaction scoreboards updated successfully.")
}

// installedPackages lists every build a transaction installed or removed, once
// per OSV ecosystem it must be looked up in. A Red Hat-family build is looked
// up in the channels its repository maps to.
func installedPackages(db *sql.DB) ([]ecoPkg, error) {
	rows, err := db.Query(`
		SELECT DISTINCT ti.package, ti.version, COALESCE(ti.release, ''), ` + Ecosystem("a.os") + `, COALESCE(ti.repo, '')
		FROM transaction_items ti
		JOIN transactions t ON ti.transaction_id = t.transaction_id AND ti.machine_id = t.machine_id
		JOIN assets a ON t.machine_id = a.machine_id AND t.hostname = a.hostname
		WHERE ti.action IN ` + models.ChangeActions + `
		  AND ti.package IS NOT NULL AND ti.version IS NOT NULL
		  AND ` + Ecosystem("a.os") + ` IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	seen := make(map[ecoPkg]bool)
	var packages []ecoPkg
	for rows.Next() {
		var p pkgKey
		var ecosystem, repo string
		if err := rows.Scan(&p.Name, &p.Version, &p.Release, &ecosystem, &repo); err != nil {
			return nil, err
		}
		ecosystems := []string{ecosystem}
		if strings.HasPrefix(ecosystem, redHatEcosystem) {
			ecosystems = ecosystems[:0]
			for _, ch := range redHatChannels(repo) {
				ecosystems = append(ecosystems, ecosystem+"::"+ch)
			}
		}
		for _, e := range ecosystems {
			ep := ecoPkg{pkgKey: p, Ecosystem: e}
			if !seen[ep] {
				seen[ep] = true
				packages = append(packages, ep)
			}
		}
	}
	return packages, rows.Err()
}

// redHatChannels maps a transaction_items.repo to the Red Hat CPE channels OSV
// files advisories under. An unrecognised repository is looked up in all three.
func redHatChannels(repo string) []string {
	r := strings.ToLower(repo)
	switch {
	case strings.Contains(r, "baseos"):
		return []string{"baseos"}
	case strings.Contains(r, "appstream"):
		return []string{"appstream"}
	case strings.Contains(r, "codeready") || r == "crb" || strings.Contains(r, "-crb-"):
		return []string{"crb"}
	default:
		return []string{"baseos", "appstream", "crb"}
	}
}

// fetchDetails fills details[id] for each id with the full OSV record, ten
// requests at a time. An id OSV cannot return stays nil, and the batch record
// stands in for it.
func fetchDetails(ids []string, details map[string]*osvVuln) {
	if len(ids) == 0 {
		return
	}
	slog.Info(fmt.Sprintf("Vulnerabilities: fetching details for %d unique CVEs...", len(ids)))

	idChan := make(chan string, len(ids))
	for _, id := range ids {
		idChan <- id
	}
	close(idChan)

	var mu sync.Mutex
	var wg sync.WaitGroup
	for range min(10, len(ids)) {
		wg.Go(func() {
			for id := range idChan {
				vuln, err := fetchOSVVuln(id)
				if err != nil {
					slog.Debug("Vulnerabilities: " + err.Error())
					continue
				}
				mu.Lock()
				details[id] = vuln
				mu.Unlock()
			}
		})
	}
	wg.Wait()
}

const upsertBatchSize = 200

// upsertVulnerabilities stores the advisories; replace says whether one
// already stored is overwritten.
func upsertVulnerabilities(db *sql.DB, records map[string]vulnRecord, replace bool) {
	onConflict := `DO NOTHING`
	if replace {
		onConflict = `DO UPDATE SET
				summary = EXCLUDED.summary,
				details = EXCLUDED.details,
				severity = EXCLUDED.severity,
				cvss_score = EXCLUDED.cvss_score,
				modified_at = EXCLUDED.modified_at,
				upstream = EXCLUDED.upstream`
	}

	all := make([]vulnRecord, 0, len(records))
	for _, r := range records {
		all = append(all, r)
	}

	for i := 0; i < len(all); i += upsertBatchSize {
		batch := all[i:min(i+upsertBatchSize, len(all))]
		values := make([]string, 0, len(batch))
		args := make([]any, 0, len(batch)*8)
		for k, r := range batch {
			n := k * 8
			values = append(values, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d::text[])",
				n+1, n+2, n+3, n+4, n+5, n+6, n+7, n+8))
			args = append(args, r.ID, r.Summary, r.Details, r.Severity, r.CVSSScore, r.ModifiedAt, r.PublishedAt, pq.Array(r.Upstream))
		}

		_, err := db.Exec(`
			INSERT INTO vulnerabilities (id, summary, details, severity, cvss_score, modified_at, published_at, upstream)
			VALUES `+strings.Join(values, ", ")+`
			ON CONFLICT (id) `+onConflict, args...)
		if err != nil {
			slog.Error("Batch upsert vulnerabilities error: " + err.Error())
		}
	}
}

func upsertPackageVulnerabilities(db *sql.DB, records []pvRecord) {
	for i := 0; i < len(records); i += upsertBatchSize {
		batch := records[i:min(i+upsertBatchSize, len(records))]
		values := make([]string, 0, len(batch))
		args := make([]any, 0, len(batch)*5)
		for k, r := range batch {
			n := k * 5
			values = append(values, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d)", n+1, n+2, n+3, n+4, n+5))
			args = append(args, r.Name, r.Version, r.Release, r.VulnerabilityID, r.Ecosystem)
		}

		_, err := db.Exec(`
			INSERT INTO package_vulnerabilities (package_name, version, release, vulnerability_id, ecosystem)
			VALUES `+strings.Join(values, ", ")+`
			ON CONFLICT DO NOTHING`, args...)
		if err != nil {
			slog.Error("Batch upsert package_vulnerabilities error: " + err.Error())
		}
	}
}
