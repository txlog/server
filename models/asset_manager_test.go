package models

import (
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/txlog/server/internal/testdb"
)

// cleanupTestData removes test data from assets table
func cleanupTestData(t *testing.T, db *sql.DB) {
	_, err := db.Exec("DELETE FROM assets WHERE hostname LIKE 'test-%'")
	if err != nil {
		t.Logf("Warning: Failed to cleanup test data: %v", err)
	}
}

func TestUpsertAsset_NewAsset(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	hostname := "test-server01"
	machineID := "test-machine-001"
	timestamp := time.Now()

	err = UpsertAsset(tx, hostname, machineID, timestamp, nil)
	if err != nil {
		t.Errorf("UpsertAsset() failed for new asset: %v", err)
	}

	// Verify asset was created
	var count int
	err = tx.QueryRow(`
		SELECT COUNT(*) FROM assets
		WHERE hostname = $1 AND machine_id = $2 AND is_active = TRUE
	`, hostname, machineID).Scan(&count)

	if err != nil {
		t.Fatalf("Failed to query asset: %v", err)
	}

	if count != 1 {
		t.Errorf("Expected 1 active asset, got %d", count)
	}
}

func TestUpsertAsset_UpdateExisting(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	hostname := "test-server02"
	machineID := "test-machine-002"
	timestamp1 := time.Now().Add(-1 * time.Hour)
	timestamp2 := time.Now()

	// First insert
	err = UpsertAsset(tx, hostname, machineID, timestamp1, nil)
	if err != nil {
		t.Fatalf("First UpsertAsset() failed: %v", err)
	}

	// Second update
	err = UpsertAsset(tx, hostname, machineID, timestamp2, nil)
	if err != nil {
		t.Errorf("Second UpsertAsset() failed: %v", err)
	}

	// Verify last_seen was updated
	var lastSeen time.Time
	err = tx.QueryRow(`
		SELECT last_seen FROM assets
		WHERE hostname = $1 AND machine_id = $2
	`, hostname, machineID).Scan(&lastSeen)

	if err != nil {
		t.Fatalf("Failed to query last_seen: %v", err)
	}

	// Allow 1 second difference for timestamp comparison
	if lastSeen.Unix() != timestamp2.Unix() {
		t.Errorf("Expected last_seen to be updated to %v, got %v", timestamp2, lastSeen)
	}
}

func TestUpsertAsset_ReplacesOldAsset(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	hostname := "test-server03"
	oldMachineID := "test-machine-003-old"
	newMachineID := "test-machine-003-new"
	timestamp := time.Now()

	// Insert old asset
	err = UpsertAsset(tx, hostname, oldMachineID, timestamp.Add(-2*time.Hour), nil)
	if err != nil {
		t.Fatalf("Failed to insert old asset: %v", err)
	}

	// Insert new asset with same hostname
	err = UpsertAsset(tx, hostname, newMachineID, timestamp, nil)
	if err != nil {
		t.Errorf("Failed to insert new asset: %v", err)
	}

	// Verify old asset is inactive
	var oldIsActive bool
	err = tx.QueryRow(`
		SELECT is_active FROM assets
		WHERE hostname = $1 AND machine_id = $2
	`, hostname, oldMachineID).Scan(&oldIsActive)

	if err != nil {
		t.Fatalf("Failed to query old asset: %v", err)
	}

	if oldIsActive {
		t.Errorf("Expected old asset to be inactive, but is_active = true")
	}

	// Verify new asset is active
	var newIsActive bool
	err = tx.QueryRow(`
		SELECT is_active FROM assets
		WHERE hostname = $1 AND machine_id = $2
	`, hostname, newMachineID).Scan(&newIsActive)

	if err != nil {
		t.Fatalf("Failed to query new asset: %v", err)
	}

	if !newIsActive {
		t.Errorf("Expected new asset to be active, but is_active = false")
	}

	// Verify only one asset is active per hostname
	var activeCount int
	err = tx.QueryRow(`
		SELECT COUNT(*) FROM assets
		WHERE hostname = $1 AND is_active = TRUE
	`, hostname).Scan(&activeCount)

	if err != nil {
		t.Fatalf("Failed to count active assets: %v", err)
	}

	if activeCount != 1 {
		t.Errorf("Expected 1 active asset per hostname, got %d", activeCount)
	}
}

func TestUpsertAsset_ReactivatesInactive(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	hostname := "test-server04"
	machineID := "test-machine-004"
	timestamp := time.Now()

	// Insert asset
	err = UpsertAsset(tx, hostname, machineID, timestamp.Add(-3*time.Hour), nil)
	if err != nil {
		t.Fatalf("Failed to insert asset: %v", err)
	}

	// Manually deactivate it
	_, err = tx.Exec(`
		UPDATE assets SET is_active = FALSE, deactivated_at = NOW()
		WHERE hostname = $1 AND machine_id = $2
	`, hostname, machineID)
	if err != nil {
		t.Fatalf("Failed to deactivate asset: %v", err)
	}

	// Reactivate by upserting again
	err = UpsertAsset(tx, hostname, machineID, timestamp, nil)
	if err != nil {
		t.Errorf("Failed to reactivate asset: %v", err)
	}

	// Verify asset is active again
	var isActive bool
	var deactivatedAt sql.NullTime
	err = tx.QueryRow(`
		SELECT is_active, deactivated_at FROM assets
		WHERE hostname = $1 AND machine_id = $2
	`, hostname, machineID).Scan(&isActive, &deactivatedAt)

	if err != nil {
		t.Fatalf("Failed to query asset: %v", err)
	}

	if !isActive {
		t.Errorf("Expected asset to be reactivated, but is_active = false")
	}

	if deactivatedAt.Valid {
		t.Errorf("Expected deactivated_at to be NULL, got %v", deactivatedAt.Time)
	}
}

func TestUpsertAsset_OneActivePerMachineAndHostname(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	machineID := "test-machine-unique-id"
	hostname1 := "test-server-01"
	hostname2 := "test-server-02"
	timestamp := time.Now()

	// 1. Insert first asset (Host1, ID)
	err = UpsertAsset(tx, hostname1, machineID, timestamp.Add(-1*time.Hour), nil)
	if err != nil {
		t.Fatalf("Failed to insert asset 1: %v", err)
	}

	// Check active count for machineID
	var count int
	err = tx.QueryRow("SELECT COUNT(*) FROM assets WHERE machine_id = $1 AND is_active = TRUE", machineID).Scan(&count)
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	if count != 1 {
		t.Errorf("Expected 1 active asset, got %d", count)
	}

	// 2. Insert second asset with SAME ID but DIFFERENT Hostname (Host2, ID)
	// This should deactivate the previous asset with the same machineID
	err = UpsertAsset(tx, hostname2, machineID, timestamp, nil)
	if err != nil {
		t.Fatalf("Failed to insert asset 2: %v", err)
	}

	// Verify Host1 is now INACTIVE
	var isActive bool
	err = tx.QueryRow("SELECT is_active FROM assets WHERE hostname = $1 AND machine_id = $2", hostname1, machineID).Scan(&isActive)
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	if isActive {
		t.Errorf("Expected asset 1 to be inactive")
	}

	// Verify Host2 is ACTIVE
	err = tx.QueryRow("SELECT is_active FROM assets WHERE hostname = $1 AND machine_id = $2", hostname2, machineID).Scan(&isActive)
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	if !isActive {
		t.Errorf("Expected asset 2 to be active")
	}

	// 3. Insert third asset with DIFFERENT ID but SAME Hostname (Host2, ID2)
	// This should deactivate the previous asset with the same hostname (Host2, ID)
	machineID2 := "test-machine-unique-id-2"
	err = UpsertAsset(tx, hostname2, machineID2, timestamp, nil)
	if err != nil {
		t.Fatalf("Failed to insert asset 3: %v", err)
	}

	// Verify Host2/ID is NOW INACTIVE (Hostname duplication not allowed)
	err = tx.QueryRow("SELECT is_active FROM assets WHERE hostname = $1 AND machine_id = $2", hostname2, machineID).Scan(&isActive)
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	if isActive {
		t.Errorf("Expected asset 2 (Host2, ID) to be deactivated")
	}

	// Verify Host2/ID2 is ACTIVE
	err = tx.QueryRow("SELECT is_active FROM assets WHERE hostname = $1 AND machine_id = $2", hostname2, machineID2).Scan(&isActive)
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	if !isActive {
		t.Errorf("Expected asset 3 (Host2, ID2) to be active")
	}
}

func TestUpsertAsset_TransactionKeepsExecutionReport(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	hostname, machineID := "test-server07", "test-machine-007"
	report := &AssetReport{
		NeedsRestarting:  sql.NullBool{Bool: true, Valid: true},
		RestartingReason: sql.NullString{String: "kernel", Valid: true},
		OS:               "AlmaLinux 9.4",
		AgentVersion:     "1.9.0",
	}
	if err := UpsertAsset(tx, hostname, machineID, time.Now().Add(-time.Minute), report); err != nil {
		t.Fatalf("execution UpsertAsset() failed: %v", err)
	}
	if err := UpsertAsset(tx, hostname, machineID, time.Now(), nil); err != nil {
		t.Fatalf("transaction UpsertAsset() failed: %v", err)
	}

	var os, agent, reason string
	var needsRestarting bool
	err = tx.QueryRow(`
		SELECT os, agent_version, needs_restarting, restarting_reason FROM assets
		WHERE hostname = $1 AND machine_id = $2`, hostname, machineID).Scan(&os, &agent, &needsRestarting, &reason)
	if err != nil {
		t.Fatalf("Failed to query asset: %v", err)
	}
	if os != report.OS || agent != report.AgentVersion || !needsRestarting || reason != "kernel" {
		t.Errorf("transaction overwrote the execution report: os=%q agent=%q needs_restarting=%v reason=%q", os, agent, needsRestarting, reason)
	}
}

// TestUpsertAsset_OldTransactionKeepsLastSeen covers an agent sending its
// history: an old transaction must not make an asset seen today look stale.
func TestUpsertAsset_OldTransactionKeepsLastSeen(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	defer cleanupTestData(t, db)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	hostname, machineID := "test-server08", "test-machine-008"
	now := time.Now().Truncate(time.Microsecond)
	if err := UpsertAsset(tx, hostname, machineID, now, nil); err != nil {
		t.Fatalf("UpsertAsset() failed: %v", err)
	}
	if err := UpsertAsset(tx, hostname, machineID, now.AddDate(-1, 0, 0), nil); err != nil {
		t.Fatalf("UpsertAsset() with an old transaction failed: %v", err)
	}

	var lastSeen time.Time
	if err := tx.QueryRow(`SELECT last_seen FROM assets WHERE machine_id = $1`, machineID).Scan(&lastSeen); err != nil {
		t.Fatalf("Failed to query last_seen: %v", err)
	}
	if !lastSeen.Equal(now) {
		t.Errorf("last_seen = %v, want %v", lastSeen, now)
	}
}
