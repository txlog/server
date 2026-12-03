package controllers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/models"
)

func GetExecutionID(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("execution_id"))
		if err != nil {
			Get404(c)
			return
		}
		execution, err := models.ScanExecution(database.QueryRowContext(c.Request.Context(),
			`SELECT `+models.ExecutionColumns+` FROM executions WHERE id = $1`, id))
		if errors.Is(err, sql.ErrNoRows) {
			Get404(c)
			return
		}
		if err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}
		render(c, "execution_id.html", gin.H{
			"title":     "Execution",
			"execution": execution,
		})
	}
}
