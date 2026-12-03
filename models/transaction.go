package models

import "time"

type Transaction struct {
	TransactionID   string            `json:"transaction_id"`
	MachineID       string            `json:"machine_id,omitempty"`
	Hostname        string            `json:"hostname"`
	BeginTime       *time.Time        `json:"begin_time"`
	EndTime         *time.Time        `json:"end_time"`
	Actions         string            `json:"actions"`
	Altered         string            `json:"altered"`
	User            string            `json:"user"`
	ReturnCode      string            `json:"return_code"`
	ReleaseVersion  string            `json:"release_version"`
	CommandLine     string            `json:"command_line"`
	Comment         string            `json:"comment"`
	ScriptletOutput string            `json:"scriptlet_output"`
	Items           []TransactionItem `json:"items,omitempty"`
	VulnsFixed      int               `json:"vulns_fixed,omitempty"`
	VulnsIntroduced int               `json:"vulns_introduced,omitempty"`
}

// TransactionColumns selects, in ScanTransaction's order, a transactions row.
const TransactionColumns = `transaction_id, hostname, begin_time, end_time, actions, altered, "user",
	return_code, release_version, command_line, comment, scriptlet_output`

// ScanTransaction reads a row selected with TransactionColumns.
func ScanTransaction(row interface{ Scan(...any) error }) (Transaction, error) {
	var t Transaction
	err := row.Scan(&t.TransactionID, &t.Hostname, &t.BeginTime, &t.EndTime, &t.Actions, &t.Altered, &t.User,
		&t.ReturnCode, &t.ReleaseVersion, &t.CommandLine, &t.Comment, &t.ScriptletOutput)
	return t, err
}
