package v1

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/models"
)

// PostExecutions Create a new execution
//
//	@Summary		Create a new execution
//	@Description	Create a new execution
//	@Tags			executions
//	@Accept			json
//	@Produce		json
//	@Param			Execution	body		models.Execution	true	"Execution data"
//	@Success		200			{string}	string				"Execution created"
//	@Success		202			{string}	string				"Execution not created"
//	@Failure		400			{string}	string				"Invalid execution data"
//	@Failure		400			{string}	string				"Invalid JSON input"
//	@Failure		500			{string}	string				"Database error"
//	@Security		ApiKeyAuth
//	@Router			/v1/executions [post]
func PostExecutions(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		body := models.Execution{}
		data, err := c.GetRawData()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, "Invalid execution data")
			return
		}
		err = json.Unmarshal(data, &body)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, "Invalid JSON input")
			slog.Error("Invalid JSON input:" + err.Error())
			return
		}

		// An agent that omits executed_at means "now".
		executedAt := time.Now()
		if body.ExecutedAt != nil {
			executedAt = *body.ExecutedAt
		}

		report := models.AssetReport{OS: body.OS, AgentVersion: body.AgentVersion}
		if body.NeedsRestarting != nil {
			report.NeedsRestarting = sql.NullBool{Bool: *body.NeedsRestarting, Valid: true}
		}
		if body.RestartingReason != nil {
			report.RestartingReason = sql.NullString{String: *body.RestartingReason, Valid: true}
		}

		tx, err := database.BeginTx(c.Request.Context(), nil)
		if err != nil {
			slog.Error("Error beginning transaction:" + err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		defer func() { _ = tx.Rollback() }() // a no-op after Commit

		_, err = tx.Exec(`
      INSERT INTO executions (
        machine_id, hostname, executed_at, success, details,
        transactions_processed, transactions_sent, agent_version, os, needs_restarting,
        restarting_reason
      ) VALUES (
        $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
      )`,
			body.MachineID,
			body.Hostname,
			executedAt,
			body.Success,
			body.Details,
			body.TransactionsProcessed,
			body.TransactionsSent,
			body.AgentVersion,
			body.OS,
			report.NeedsRestarting,
			report.RestartingReason,
		)

		if err != nil {
			slog.Error("Error inserting execution:" + err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		err = models.UpsertAsset(tx, body.Hostname, body.MachineID, executedAt, &report)
		if err != nil {
			slog.Error("Error upserting asset:" + err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Failed to update asset registry"})
			return
		}

		if err = tx.Commit(); err != nil {
			slog.Error("Error committing execution:" + err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Execution created"})
	}
}

// GetExecutions List executions
//
//	@Summary		List executions
//	@Description	List executions
//	@Tags			executions
//	@Accept			json
//	@Produce		json
//	@Param			machine_id	query		string	false	"Machine ID"
//	@Param			success		query		boolean	false	"Success"
//	@Param			limit		query		int		false	"Limit (default 100, max 500)"
//	@Param			offset		query		int		false	"Offset (default 0)"
//	@Success		200			{object}	interface{}
//	@Failure		400			{string}	string	"Invalid execution data"
//	@Failure		400			{string}	string	"Invalid JSON input"
//	@Failure		500			{string}	string	"Database error"
//	@Security		ApiKeyAuth
//	@Router			/v1/executions [get]
func GetExecutions(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		machineID := c.Query("machine_id")
		success := c.Query("success")

		if machineID == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, "machine_id is required")
			return
		}

		limit, offset := limitOffset(c)

		rows, err := database.QueryContext(c.Request.Context(), `
			SELECT `+models.ExecutionColumns+`
			FROM executions
			WHERE machine_id = $1 AND ($2 = '' OR success = ($2 = 'true'))
			ORDER BY executed_at DESC LIMIT $3 OFFSET $4`,
			machineID, success, limit, offset)
		if err != nil {
			slog.Error("Error querying executions:" + err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		defer rows.Close()

		executions := []models.Execution{}
		for rows.Next() {
			execution, err := models.ScanExecution(rows)
			if err != nil {
				slog.Error("Error iterating executions:" + err.Error())
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
				return
			}
			executions = append(executions, execution)
		}
		if err := rows.Err(); err != nil {
			slog.Error("Error iterating executions:" + err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}

		c.JSON(http.StatusOK, executions)
	}
}
