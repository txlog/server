package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// TransactionAsset joins the asset, aliased a, that recorded transaction t:
// the machine under the hostname it had then.
const TransactionAsset = `a.machine_id = t.machine_id AND a.hostname = t.hostname`

// StaleAsset is the condition on assets that holds for an asset that has not
// reported for 15 days.
var StaleAsset = fmt.Sprintf("last_seen < NOW() - make_interval(days => %d)", StaleAfterDays)

// StaleAfterDays is how long an asset may stay silent before it counts as
// inactive.
const StaleAfterDays = 15

// AssetReport is what an execution reports about the machine besides being
// alive.
type AssetReport struct {
	NeedsRestarting  sql.NullBool
	RestartingReason sql.NullString
	OS               string
	AgentVersion     string
}

// UpsertAsset records that hostname/machineID was seen at seenAt, making it
// the active asset for both. last_seen never moves back, since agents also
// send old transactions. report updates what the machine last reported; nil
// keeps what is stored.
func UpsertAsset(tx *sql.Tx, hostname, machineID string, seenAt time.Time, report *AssetReport) error {
	var assetID int
	var isActive bool
	err := tx.QueryRow(`
		SELECT asset_id, is_active FROM assets
		WHERE hostname = $1 AND machine_id = $2
	`, hostname, machineID).Scan(&assetID, &isActive)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	exists := err == nil

	if !exists || !isActive {
		_, err := tx.Exec(`
			UPDATE assets
			SET is_active = FALSE, deactivated_at = CURRENT_TIMESTAMP
			WHERE (machine_id = $1 OR hostname = $2) AND is_active = TRUE
		`, machineID, hostname)
		if err != nil {
			return err
		}
	}

	if !exists {
		if report == nil {
			report = &AssetReport{}
		}
		_, err = tx.Exec(`
			INSERT INTO assets (hostname, machine_id, first_seen, last_seen, is_active, created_at, needs_restarting, restarting_reason, os, agent_version)
			VALUES ($1, $2, $3, $3, TRUE, CURRENT_TIMESTAMP, $4, $5, $6, $7)
		`, hostname, machineID, seenAt, report.NeedsRestarting, report.RestartingReason, report.OS, report.AgentVersion)
		if err == nil {
			slog.Debug("Created new asset: hostname=" + hostname + " machine_id=" + machineID)
		}
		return err
	}

	if report == nil {
		_, err = tx.Exec(`
			UPDATE assets SET last_seen = GREATEST(last_seen, $1), is_active = TRUE, deactivated_at = NULL
			WHERE asset_id = $2`, seenAt, assetID)
	} else {
		_, err = tx.Exec(`
			UPDATE assets
			SET last_seen = GREATEST(last_seen, $1), is_active = TRUE, deactivated_at = NULL,
			    needs_restarting = $2, restarting_reason = $3, os = $4, agent_version = $5
			WHERE asset_id = $6
		`, seenAt, report.NeedsRestarting, report.RestartingReason, report.OS, report.AgentVersion, assetID)
	}
	if err == nil && !isActive {
		slog.Info("Reactivated asset: hostname=" + hostname + " machine_id=" + machineID)
	}
	return err
}

// DeleteMachines removes every asset whose machine_id the subquery machineIDs
// returns, with its transactions, items and executions, in one database
// transaction. It returns the number of asset rows removed.
func DeleteMachines(ctx context.Context, db *sql.DB, machineIDs string, args ...any) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var deleted int64
	for _, table := range []string{"transaction_items", "transactions", "executions", "assets"} {
		res, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE machine_id IN (`+machineIDs+`)`, args...)
		if err != nil {
			return 0, err
		}
		deleted, _ = res.RowsAffected()
	}
	return deleted, tx.Commit()
}

// CountActiveAssets returns how many assets are active.
func CountActiveAssets(ctx context.Context, db *sql.DB) (int, error) {
	var n int
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM assets WHERE is_active = TRUE`).Scan(&n)
	return n, err
}
