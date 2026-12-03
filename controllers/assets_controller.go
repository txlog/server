package controllers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/models"
)

// assetRow is an asset as the asset pages show it.
type assetRow struct {
	MachineID        string
	Hostname         string
	OS               string
	AgentVersion     string
	LastSeen         *time.Time
	NeedsRestarting  *bool
	RestartingReason string
}

const assetRowColumns = `a.machine_id, a.hostname, COALESCE(a.os, ''), COALESCE(a.agent_version, ''),
	a.last_seen, a.needs_restarting, COALESCE(a.restarting_reason, '')`

func scanAssetRow(row interface{ Scan(...any) error }) (assetRow, error) {
	var r assetRow
	err := row.Scan(&r.MachineID, &r.Hostname, &r.OS, &r.AgentVersion, &r.LastSeen, &r.NeedsRestarting, &r.RestartingReason)
	return r, err
}

// GetAssetsIndex lists active assets, 100 per page. ?search matches the
// hostname, or the machine ID when it looks like one, and may carry topology
// keywords env:<name>, svc:<name> and pod:<id>. ?restart=true keeps assets
// that need a restart; ?inactive=true keeps those silent for 15 days.
func GetAssetsIndex(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		search := c.Query("search")
		restart := c.Query("restart")
		inactive := c.Query("inactive")

		envFilter := extractKeyword(&search, "env:")
		svcFilter := extractKeyword(&search, "svc:")
		podFilter := extractKeyword(&search, "pod:")
		search = strings.TrimSpace(search)

		var where []string
		var args []any
		arg := func(v any) string {
			args = append(args, v)
			return "$" + strconv.Itoa(len(args))
		}

		if search != "" {
			column := "a.hostname"
			if isMachineID(search) {
				column = "a.machine_id"
			}
			where = append(where, column+" ILIKE "+arg(likePattern(search)))
		}
		if restart == "true" {
			where = append(where, "a.needs_restarting IS TRUE")
		}
		if inactive == "true" {
			where = append(where, models.StaleAsset)
		}
		if envFilter != "" {
			p := arg(envFilter)
			where = append(where, "tp.matched AND (env.name ILIKE "+p+" OR env.match_value ILIKE "+p+")")
		}
		if svcFilter != "" {
			p := arg(svcFilter)
			where = append(where, "tp.matched AND (svc.name ILIKE "+p+" OR svc.match_value ILIKE "+p+")")
		}
		if podFilter != "" {
			where = append(where, models.AssetPod+" = "+arg(podFilter))
		}

		from := `FROM assets a ` + models.AssetTopologyJoins + ` WHERE a.is_active`
		for _, w := range where {
			from += " AND " + w
		}

		const limit = 100
		page := pageParam(c)
		offset := (page - 1) * limit

		var total int
		if err := database.QueryRowContext(c.Request.Context(), `SELECT COUNT(DISTINCT a.hostname) `+from, args...).Scan(&total); err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		rows, err := database.QueryContext(c.Request.Context(),
			`SELECT `+assetRowColumns+` `+from+` ORDER BY a.hostname LIMIT `+arg(limit)+` OFFSET `+arg(offset), args...)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}
		defer rows.Close()

		assets := []assetRow{}
		for rows.Next() {
			a, err := scanAssetRow(rows)
			if err != nil {
				renderError(c, http.StatusInternalServerError, err)
				return
			}
			assets = append(assets, a)
		}
		if err := rows.Err(); err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		render(c, "assets.html", gin.H{
			"title":        "Assets",
			"assets":       assets,
			"page":         page,
			"totalPages":   (total + limit - 1) / limit,
			"totalRecords": total,
			"limit":        limit,
			"offset":       offset,
			"search":       c.Query("search"),
			"restart":      restart,
			"inactive":     inactive,
		})
	}
}

// isMachineID reports whether s looks like a machine ID: 32 ASCII letters or
// digits.
func isMachineID(s string) bool {
	if len(s) != 32 {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return true
}

// likePattern turns a search term into an ILIKE pattern that matches it
// anywhere, with * as a wildcard.
func likePattern(search string) string {
	return "%" + strings.ReplaceAll(search, "*", "%") + "%"
}

// DeleteMachineID deletes the asset with the given machine ID and all its
// data, then returns to the asset list.
func DeleteMachineID(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		machineID := c.Param("machine_id")
		if _, err := models.DeleteMachines(c.Request.Context(), database, `SELECT $1::text`, machineID); err != nil {
			renderError(c, http.StatusInternalServerError, fmt.Errorf("failed to delete asset %s: %w", machineID, err))
			return
		}
		c.Redirect(http.StatusSeeOther, "/assets")
	}
}

// GetMachineID shows one asset: its last 50 transactions, its last 10
// executions that sent transactions, and the other assets that had its
// hostname.
func GetMachineID(database *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		machineID := c.Param("machine_id")

		asset, err := scanAssetRow(database.QueryRowContext(ctx, `
			SELECT `+assetRowColumns+` FROM assets a
			WHERE a.machine_id = $1
			ORDER BY a.is_active DESC, a.last_seen DESC
			LIMIT 1`, machineID))
		if errors.Is(err, sql.ErrNoRows) {
			Get404(c)
			return
		}
		if err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		rows, err := database.QueryContext(ctx, `
			SELECT `+models.ExecutionColumns+`
			FROM executions
			WHERE machine_id = $1 AND transactions_sent > 0
			ORDER BY executed_at DESC
			LIMIT 10`, machineID)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}
		defer rows.Close()
		var executions []models.Execution
		for rows.Next() {
			e, err := models.ScanExecution(rows)
			if err != nil {
				renderError(c, http.StatusInternalServerError, err)
				return
			}
			executions = append(executions, e)
		}
		if err := rows.Err(); err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		rows, err = database.QueryContext(ctx, `
			SELECT transaction_id, begin_time, actions, altered, "user", command_line,
			       COALESCE(vulns_fixed, 0), COALESCE(vulns_introduced, 0)
			FROM transactions
			WHERE machine_id = $1
			ORDER BY transaction_id DESC
			LIMIT 50`, machineID)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}
		defer rows.Close()
		var transactions []models.Transaction
		for rows.Next() {
			var t models.Transaction
			if err := rows.Scan(&t.TransactionID, &t.BeginTime, &t.Actions, &t.Altered, &t.User, &t.CommandLine,
				&t.VulnsFixed, &t.VulnsIntroduced); err != nil {
				renderError(c, http.StatusInternalServerError, err)
				return
			}
			transactions = append(transactions, t)
		}
		if err := rows.Err(); err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		rows, err = database.QueryContext(ctx, `
			SELECT `+assetRowColumns+` FROM assets a
			WHERE a.hostname = $1 AND a.machine_id != $2
			ORDER BY a.last_seen DESC`, asset.Hostname, machineID)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}
		defer rows.Close()
		var otherAssets []assetRow
		for rows.Next() {
			a, err := scanAssetRow(rows)
			if err != nil {
				renderError(c, http.StatusInternalServerError, err)
				return
			}
			otherAssets = append(otherAssets, a)
		}
		if err := rows.Err(); err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		render(c, "machine_id.html", gin.H{
			"asset":        asset,
			"machine_id":   machineID,
			"transactions": transactions,
			"executions":   executions,
			"other_assets": otherAssets,
		})
	}
}

// extractKeyword removes the first "<prefix><value>" token, the value ending
// at a space, from *search and returns the value.
//
//	search = "env:production webserver"
//	extractKeyword(&search, "env:") → "production", search = "webserver"
func extractKeyword(search *string, prefix string) string {
	s := *search
	idx := strings.Index(strings.ToLower(s), strings.ToLower(prefix))
	if idx == -1 {
		return ""
	}
	rest := s[idx+len(prefix):]
	value, after, _ := strings.Cut(rest, " ")
	*search = strings.TrimSpace(s[:idx] + " " + after)
	return strings.TrimSpace(value)
}
