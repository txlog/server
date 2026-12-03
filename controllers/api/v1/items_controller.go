package v1

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/models"
)

// GetItemIDs Get the saved item IDs for a transaction
//
//	@Summary		Get saved item IDs for a transaction
//	@Description	Get saved item IDs for a transaction
//	@Tags			items
//	@Accept			json
//	@Produce		json
//
//	@Param			machine_id		query		string	false	"Machine ID"
//	@Param			transaction_id	query		string	false	"Transaction ID. If not provided, the last transaction will be used."
//
//	@Success		200				{object}	interface{}
//	@Security		ApiKeyAuth
//	@Router			/v1/items/ids [get]
func GetItemIDs(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		machineID, transactionID, ok := itemsTransaction(c, database)
		if !ok {
			return
		}

		rows, err := database.QueryContext(c.Request.Context(), `
      SELECT item_id
      FROM public.transaction_items
      WHERE machine_id = $1
      AND transaction_id = $2
      ORDER BY item_id ASC`,
			machineID,
			transactionID,
		)
		if err != nil {
			slog.Error("Couldn't get saved item_ids for this transaction: " + err.Error())
			c.AbortWithStatusJSON(http.StatusBadRequest, "Couldn't get saved item_ids for this transaction.")
			return
		}
		defer rows.Close()

		var items []int
		for rows.Next() {
			var id int
			if err := rows.Scan(&id); err != nil {
				slog.Error("Error scanning transaction_ids: " + err.Error())
				c.AbortWithStatusJSON(http.StatusInternalServerError, "Error scanning transaction_ids")
				return
			}
			items = append(items, id)
		}
		if err := rows.Err(); err != nil {
			slog.Error("Error scanning transaction_ids: " + err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, "Error scanning transaction_ids")
			return
		}

		if items == nil {
			c.JSON(http.StatusOK, []int{})
			return
		}
		c.JSON(http.StatusOK, items)
	}
}

// GetItems Get the saved items for a transaction
//
//	@Summary		Get saved items for a transaction
//	@Description	Get saved items for a transaction
//	@Tags			items
//	@Accept			json
//	@Produce		json
//	@Param			machine_id		query		string	false	"Machine ID"
//	@Param			transaction_id	query		string	false	"Transaction ID. If not provided, the last transaction will be used."
//	@Success		200				{object}	interface{}
//	@Security		ApiKeyAuth
//	@Router			/v1/items [get]
func GetItems(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		machineID, transactionID, ok := itemsTransaction(c, database)
		if !ok {
			return
		}

		transaction, err := models.ScanTransaction(database.QueryRowContext(c.Request.Context(), `
			SELECT `+models.TransactionColumns+`
			FROM public.transactions
			WHERE machine_id = $1 AND transaction_id = $2`,
			machineID, transactionID))
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusOK, gin.H{})
			return
		}
		if err != nil {
			slog.Error("Error querying transaction: " + err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}

		rows, err := database.QueryContext(c.Request.Context(), `
    SELECT
      action,
      package,
      version,
      release,
      epoch,
      arch,
      repo,
      from_repo
    FROM public.transaction_items
    WHERE machine_id = $1
    AND transaction_id = $2
    ORDER BY item_id ASC`,
			machineID,
			transactionID,
		)

		if err != nil {
			slog.Error("Error querying items: " + err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		defer rows.Close()

		for rows.Next() {
			var transactionItem models.TransactionItem
			err := rows.Scan(
				&transactionItem.Action,
				&transactionItem.Name,
				&transactionItem.Version,
				&transactionItem.Release,
				&transactionItem.Epoch,
				&transactionItem.Arch,
				&transactionItem.Repo,
				&transactionItem.FromRepo,
			)

			if err != nil {
				slog.Error("Error reading transaction item: " + err.Error())
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
				return
			}

			transaction.Items = append(transaction.Items, transactionItem)
		}
		if err := rows.Err(); err != nil {
			slog.Error("Error reading transaction item: " + err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}

		c.JSON(http.StatusOK, transaction)
	}
}

// itemsTransaction reads ?machine_id and ?transaction_id, which defaults to
// the machine's latest transaction that has items. On failure it answers the
// request and returns false.
func itemsTransaction(c *gin.Context, db *sql.DB) (machineID, transactionID string, ok bool) {
	machineID = c.Query("machine_id")
	transactionID = c.Query("transaction_id")
	if machineID == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, "machine_id is required")
		return "", "", false
	}
	if transactionID != "" {
		return machineID, transactionID, true
	}
	err := db.QueryRowContext(c.Request.Context(), `
		SELECT transaction_id FROM transaction_items
		WHERE machine_id = $1
		ORDER BY transaction_id DESC
		LIMIT 1`, machineID).Scan(&transactionID)
	if errors.Is(err, sql.ErrNoRows) {
		c.AbortWithStatusJSON(http.StatusBadRequest, "No transactions found for this machine")
		return "", "", false
	}
	if err != nil {
		slog.Error("Error finding the latest transaction: " + err.Error())
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return "", "", false
	}
	return machineID, transactionID, true
}
