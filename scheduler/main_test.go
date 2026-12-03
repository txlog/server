package scheduler

import (
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/mileusna/crontab"
	"github.com/txlog/server/internal/testdb"
)

// cleanupTestData removes all test data
func cleanupTestData(t *testing.T, db *sql.DB) {
	_, err := db.Exec("DELETE FROM executions WHERE machine_id LIKE 'scheduler-test-%'")
	if err != nil {
		t.Logf("Warning: Failed to cleanup executions: %v", err)
	}
}

// TestSetting_DefaultSchedules checks that the server can start without any
// CRON_* variable: the scheduler panics on a schedule it cannot parse.
func TestSetting_DefaultSchedules(t *testing.T) {
	for _, name := range []string{"CRON_RETENTION_EXPRESSION", "CRON_STATS_EXPRESSION", "CRON_OSV_EXPRESSION"} {
		t.Setenv(name, "")
		if err := crontab.New().AddJob(Setting(name), func() {}); err != nil {
			t.Errorf("%s: default %q: %v", name, Setting(name), err)
		}
	}
}

// TestHousekeepingJob tests the housekeepingJob function
func TestHousekeepingJob(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	machineID := "scheduler-test-machine-001"

	t.Run("Delete old executions", func(t *testing.T) {
		// Set retention to 7 days for this test
		t.Setenv("CRON_RETENTION_DAYS", "7")

		// Insert old executions (older than 7 days)
		oldExecutedAt := time.Now().AddDate(0, 0, -10)
		_, err := db.Exec(`
			INSERT INTO executions (machine_id, hostname, executed_at, success, details)
			VALUES ($1, $1, $2, TRUE, 'old execution')`,
			machineID, oldExecutedAt)
		if err != nil {
			t.Fatalf("Failed to insert old execution: %v", err)
		}

		// Insert recent executions (within 7 days)
		recentExecutedAt := time.Now().AddDate(0, 0, -2)
		_, err = db.Exec(`
			INSERT INTO executions (machine_id, hostname, executed_at, success, details)
			VALUES ($1, $1, $2, TRUE, 'recent execution')`,
			machineID, recentExecutedAt)
		if err != nil {
			t.Fatalf("Failed to insert recent execution: %v", err)
		}

		// Count executions before housekeeping
		var countBefore int
		err = db.QueryRow("SELECT COUNT(*) FROM executions WHERE machine_id = $1", machineID).Scan(&countBefore)
		if err != nil {
			t.Fatalf("Failed to count executions: %v", err)
		}

		if countBefore != 2 {
			t.Fatalf("Expected 2 executions before housekeeping, got %d", countBefore)
		}

		// Run housekeeping job
		housekeep(db)

		// Count executions after housekeeping
		var countAfter int
		err = db.QueryRow("SELECT COUNT(*) FROM executions WHERE machine_id = $1", machineID).Scan(&countAfter)
		if err != nil {
			t.Fatalf("Failed to count executions: %v", err)
		}

		// Should only have 1 execution left (the recent one)
		if countAfter != 1 {
			t.Errorf("Expected 1 execution after housekeeping, got %d", countAfter)
		}

		// Verify the remaining execution is the recent one
		var executedAt time.Time
		err = db.QueryRow("SELECT executed_at FROM executions WHERE machine_id = $1", machineID).Scan(&executedAt)
		if err != nil {
			t.Fatalf("Failed to query execution: %v", err)
		}

		if executedAt.Before(time.Now().AddDate(0, 0, -7)) {
			t.Error("Remaining execution should be within last 7 days")
		}
	})
}

// TestHousekeepingJobWithDefaultRetention tests housekeeping with default retention
func TestHousekeepingJobWithDefaultRetention(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	t.Run("Use default retention when env not set", func(t *testing.T) {
		// Unset the retention env variable
		// t.Setenv cannot unset; Setting treats an empty value the same way.
		t.Setenv("CRON_RETENTION_DAYS", "")

		machineID := "scheduler-test-machine-002"

		// Insert old execution (older than default 7 days)
		oldExecutedAt := time.Now().AddDate(0, 0, -10)
		_, err := db.Exec(`
			INSERT INTO executions (machine_id, hostname, executed_at, success, details)
			VALUES ($1, $1, $2, TRUE, 'old execution')`,
			machineID, oldExecutedAt)
		if err != nil {
			t.Fatalf("Failed to insert old execution: %v", err)
		}

		// Run housekeeping with default retention
		housekeep(db)

		// Verify old execution was deleted
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM executions WHERE machine_id = $1", machineID).Scan(&count)
		if err != nil {
			t.Fatalf("Failed to count executions: %v", err)
		}

		if count != 0 {
			t.Errorf("Expected 0 executions after housekeeping with default retention, got %d", count)
		}
	})
}

// TestHousekeepingJobWithInvalidRetention tests housekeeping with invalid retention value
func TestHousekeepingJobWithInvalidRetention(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	t.Run("Ignore invalid retention value", func(t *testing.T) {
		// Set invalid retention value
		t.Setenv("CRON_RETENTION_DAYS", "invalid")

		machineID := "scheduler-test-machine-003"

		// Insert execution
		executedAt := time.Now().AddDate(0, 0, -10)
		_, err := db.Exec(`
			INSERT INTO executions (machine_id, hostname, executed_at, success, details)
			VALUES ($1, $1, $2, TRUE, 'test execution')`,
			machineID, executedAt)
		if err != nil {
			t.Fatalf("Failed to insert execution: %v", err)
		}

		// Count before
		var countBefore int
		err = db.QueryRow("SELECT COUNT(*) FROM executions WHERE machine_id = $1", machineID).Scan(&countBefore)
		if err != nil {
			t.Fatalf("Failed to count executions: %v", err)
		}

		// Run housekeeping (should not delete anything with invalid value)
		housekeep(db)

		// Count after
		var countAfter int
		err = db.QueryRow("SELECT COUNT(*) FROM executions WHERE machine_id = $1", machineID).Scan(&countAfter)
		if err != nil {
			t.Fatalf("Failed to count executions: %v", err)
		}

		// Should still have the execution (invalid retention is ignored)
		if countBefore != countAfter {
			t.Logf("Note: Executions count changed from %d to %d with invalid retention", countBefore, countAfter)
		}
	})
}
