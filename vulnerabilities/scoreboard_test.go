package vulnerabilities

import (
	"testing"
	"time"

	"github.com/txlog/server/internal/testdb"
)

// TestUpdateScoreboards covers an upgrade away from a vulnerable build: the
// transaction is credited with the fix, its severity and its CVSS score.
func TestUpdateScoreboards(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	cleanup := func() {
		for _, stmt := range []string{
			`DELETE FROM transaction_items WHERE machine_id = 'score-test-machine'`,
			`DELETE FROM transactions WHERE machine_id = 'score-test-machine'`,
			`DELETE FROM assets WHERE machine_id = 'score-test-machine'`,
			`DELETE FROM vulnerabilities WHERE id = 'SCORETEST-1'`,
		} {
			if _, err := db.Exec(stmt); err != nil {
				t.Errorf("cleanup %q: %v", stmt, err)
			}
		}
	}
	cleanup()
	defer cleanup()

	now := time.Now()
	for _, stmt := range []string{
		`INSERT INTO assets (hostname, machine_id, first_seen, last_seen, is_active, os)
			VALUES ('score-test-host', 'score-test-machine', $1, $1, TRUE, 'AlmaLinux 9.4')`,
		`INSERT INTO transactions (transaction_id, machine_id, hostname, begin_time, end_time)
			VALUES (1, 'score-test-machine', 'score-test-host', $1, $1)`,
	} {
		if _, err := db.Exec(stmt, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO transaction_items (transaction_id, machine_id, action, package, version, release, arch)
		VALUES (1, 'score-test-machine', 'Upgrade', 'scoretest-lib', '2.0', '1.el9', 'x86_64'),
		       (1, 'score-test-machine', 'Upgraded', 'scoretest-lib', '1.0', '1.el9', 'x86_64')`); err != nil {
		t.Fatal(err)
	}

	vulnerable := pkgKey{Name: "scoretest-lib", Version: "1.0", Release: "1.el9"}
	upsertVulnerabilities(db, map[string]vulnRecord{
		"SCORETEST-1": {ID: "SCORETEST-1", Summary: "Critical: scoretest-lib update", Severity: "CRITICAL", CVSSScore: 9.8},
	}, true)
	upsertPackageVulnerabilities(db, []pvRecord{{ecoPkg{vulnerable, "AlmaLinux:9"}, "SCORETEST-1"}})
	updateScoreboards(db, map[pkgKey]bool{vulnerable: true})

	var fixed, introduced, critical int
	var risk float64
	if err := db.QueryRow(`SELECT vulns_fixed, vulns_introduced, critical_vulns_fixed, risk_score_mitigated
		FROM transactions WHERE machine_id = 'score-test-machine'`).Scan(&fixed, &introduced, &critical, &risk); err != nil {
		t.Fatal(err)
	}
	if fixed != 1 || introduced != 0 || critical != 1 || risk != 9.8 {
		t.Errorf("got fixed=%d introduced=%d critical=%d risk=%v, want 1, 0, 1, 9.8", fixed, introduced, critical, risk)
	}
}
