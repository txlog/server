package tests

import (
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/txlog/server/internal/testdb"
	"github.com/txlog/server/models"
)

// cleanupIntegrationTestData removes all test data
func cleanupIntegrationTestData(t *testing.T, db *sql.DB) {
	_, err := db.Exec("DELETE FROM assets WHERE machine_id LIKE 'integration-test-%'")
	if err != nil {
		t.Logf("Warning: Failed to cleanup assets: %v", err)
	}
}

// TestFullAssetLifecycle tests the complete lifecycle of an asset
func TestFullAssetLifecycle(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	defer cleanupIntegrationTestData(t, db)

	hostname := "integration-test-web01"
	machineID1 := "integration-test-machine-001"
	machineID2 := "integration-test-machine-002"

	t.Run("Create initial asset", func(t *testing.T) {
		tx, _ := db.Begin()
		defer tx.Rollback()

		timestamp := time.Now()
		err := models.UpsertAsset(tx, hostname, machineID1, timestamp, nil)
		if err != nil {
			t.Fatalf("Failed to create asset: %v", err)
		}

		if err := tx.Commit(); err != nil {
			t.Fatalf("Failed to commit: %v", err)
		}

		// Verify asset is active
		asset, err := testdb.ActiveAsset(db, hostname)
		if err != nil {
			t.Fatalf("Failed to get active asset: %v", err)
		}

		if asset.MachineID != machineID1 {
			t.Errorf("Expected machine_id %s, got %s", machineID1, asset.MachineID)
		}

		if !asset.IsActive {
			t.Errorf("Expected asset to be active")
		}
	})

	t.Run("Replace asset with new machine_id", func(t *testing.T) {
		tx, _ := db.Begin()
		defer tx.Rollback()

		timestamp := time.Now()
		err := models.UpsertAsset(tx, hostname, machineID2, timestamp, nil)
		if err != nil {
			t.Fatalf("Failed to create replacement asset: %v", err)
		}

		if err := tx.Commit(); err != nil {
			t.Fatalf("Failed to commit: %v", err)
		}

		// Verify new asset is active
		asset, err := testdb.ActiveAsset(db, hostname)
		if err != nil {
			t.Fatalf("Failed to get active asset: %v", err)
		}

		if asset.MachineID != machineID2 {
			t.Errorf("Expected new machine_id %s, got %s", machineID2, asset.MachineID)
		}

		// Verify old asset is inactive
		oldAsset, err := testdb.AssetByMachineID(db, machineID1)
		if err != nil {
			t.Fatalf("Failed to get old asset: %v", err)
		}

		if oldAsset.IsActive {
			t.Errorf("Expected old asset to be inactive")
		}
	})
}
