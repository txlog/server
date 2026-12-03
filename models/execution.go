package models

import "time"

type Execution struct {
	ExecutionID           string     `json:"execution_id,omitempty"`
	MachineID             string     `json:"machine_id"`
	Hostname              string     `json:"hostname"`
	ExecutedAt            *time.Time `json:"executed_at"`
	Success               bool       `json:"success"`
	Details               string     `json:"details,omitempty"`
	TransactionsProcessed int        `json:"transactions_processed,omitempty"`
	TransactionsSent      int        `json:"transactions_sent,omitempty"`
	AgentVersion          string     `json:"agent_version,omitempty"`
	OS                    string     `json:"os,omitempty"`
	NeedsRestarting       *bool      `json:"needs_restarting,omitempty"`
	RestartingReason      *string    `json:"restarting_reason,omitempty"`
}

// ExecutionColumns selects, in ScanExecution's order, an executions row.
const ExecutionColumns = `id, machine_id, hostname, executed_at, success, COALESCE(details, ''),
	COALESCE(transactions_processed, 0), COALESCE(transactions_sent, 0),
	COALESCE(agent_version, ''), COALESCE(os, ''), needs_restarting, restarting_reason`

// ScanExecution reads a row selected with ExecutionColumns.
func ScanExecution(row interface{ Scan(...any) error }) (Execution, error) {
	var e Execution
	err := row.Scan(&e.ExecutionID, &e.MachineID, &e.Hostname, &e.ExecutedAt, &e.Success, &e.Details,
		&e.TransactionsProcessed, &e.TransactionsSent, &e.AgentVersion, &e.OS, &e.NeedsRestarting, &e.RestartingReason)
	return e, err
}
