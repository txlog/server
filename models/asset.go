package models

import "time"

// AssetInfo names an asset in the API. FirstSeen keeps the begin_time name
// that /v1/machines/ids has always answered with.
type AssetInfo struct {
	Hostname  string     `json:"hostname"`
	MachineID string     `json:"machine_id"`
	FirstSeen *time.Time `json:"begin_time,omitempty"`
}
