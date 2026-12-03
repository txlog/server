package testdb

import (
	"database/sql"
	"time"
)

// Asset is a row of the assets table, as tests check it.
type Asset struct {
	AssetID          int
	Hostname         string
	MachineID        string
	FirstSeen        time.Time
	LastSeen         time.Time
	IsActive         bool
	CreatedAt        time.Time
	DeactivatedAt    *time.Time
	NeedsRestarting  *bool
	RestartingReason *string
}

const assetColumns = `asset_id, hostname, machine_id, first_seen, last_seen, is_active, created_at,
	deactivated_at, needs_restarting, restarting_reason`

func scanAsset(row *sql.Row) (*Asset, error) {
	var a Asset
	err := row.Scan(&a.AssetID, &a.Hostname, &a.MachineID, &a.FirstSeen, &a.LastSeen, &a.IsActive,
		&a.CreatedAt, &a.DeactivatedAt, &a.NeedsRestarting, &a.RestartingReason)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ActiveAsset returns the active asset with the hostname, or sql.ErrNoRows.
func ActiveAsset(db *sql.DB, hostname string) (*Asset, error) {
	return scanAsset(db.QueryRow(`SELECT `+assetColumns+` FROM assets WHERE hostname = $1 AND is_active`, hostname))
}

// AssetByMachineID returns an asset with the machine ID, or sql.ErrNoRows.
func AssetByMachineID(db *sql.DB, machineID string) (*Asset, error) {
	return scanAsset(db.QueryRow(`SELECT `+assetColumns+` FROM assets WHERE machine_id = $1 LIMIT 1`, machineID))
}
