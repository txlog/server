package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
)

// MonthlyPackageUpdate is a build installed during a month on machines of one
// operating system.
type MonthlyPackageUpdate struct {
	OSVersion string
	Package   string
	Version   string
	Release   string
	Arch      string
	Machines  int
	Updates   int
}

// RPM returns the build's file name without the .rpm extension.
func (u MonthlyPackageUpdate) RPM() string {
	return fmt.Sprintf("%s-%s-%s.%s", u.Package, u.Version, u.Release, u.Arch)
}

// ParseReportMonth validates the month (1-12) and year (2000-2100) of a
// monthly report request.
func ParseReportMonth(month, year string) (int, int, error) {
	if month == "" || year == "" {
		return 0, 0, errors.New("month and year parameters are required")
	}
	m, err := strconv.Atoi(month)
	if err != nil || m < 1 || m > 12 {
		return 0, 0, errors.New("invalid month parameter")
	}
	y, err := strconv.Atoi(year)
	if err != nil || y < 2000 || y > 2100 {
		return 0, 0, errors.New("invalid year parameter")
	}
	return m, y, nil
}

// MonthlyPackageUpdates returns the 500 builds installed during the month on
// the most machines.
func MonthlyPackageUpdates(ctx context.Context, db *sql.DB, month, year int) ([]MonthlyPackageUpdate, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT
			COALESCE(a.os, 'Unknown OS'),
			ti.package, ti.version, COALESCE(ti.release, ''), COALESCE(ti.arch, ''),
			COUNT(DISTINCT ti.machine_id) AS machines,
			COUNT(*) AS updates
		FROM transaction_items AS ti
		JOIN transactions AS t ON ti.transaction_id = t.transaction_id AND ti.machine_id = t.machine_id
		LEFT JOIN LATERAL (
			SELECT os FROM assets
			WHERE machine_id = ti.machine_id AND os <> ''
			ORDER BY last_seen DESC LIMIT 1
		) a ON true
		WHERE ti.action IN `+InstallActions+`
		  AND EXTRACT(MONTH FROM t.begin_time) = $1
		  AND EXTRACT(YEAR FROM t.begin_time) = $2
		GROUP BY a.os, ti.package, ti.version, ti.release, ti.arch
		ORDER BY machines DESC, updates DESC
		LIMIT 500`, month, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	updates := []MonthlyPackageUpdate{}
	for rows.Next() {
		var u MonthlyPackageUpdate
		if err := rows.Scan(&u.OSVersion, &u.Package, &u.Version, &u.Release, &u.Arch, &u.Machines, &u.Updates); err != nil {
			return nil, err
		}
		updates = append(updates, u)
	}
	return updates, rows.Err()
}
