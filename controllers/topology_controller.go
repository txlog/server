package controllers

import (
	"database/sql"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/models"
)

// TopologyView is the data passed to topology.html.
type TopologyView struct {
	Environments      []models.EnvironmentName
	Services          []models.ServiceName
	SelectedEnv       *models.EnvironmentName
	SelectedSvc       *models.ServiceName
	Pods              []PodView
	OutOfTopology     []PodAsset
	HasPatterns       bool // true if at least one topology_pattern exists
	TotalAssets       int  // sum of all assets across pods + out-of-topology
	TotalNeedsRestart int  // sum of needs_restarting across all pods
	SelectionRequired bool // true if user needs to select env/svc to see data
}

// PodView represents one pod group within the topology view.
type PodView struct {
	PodID        string // "01", "00001", or "Default"
	Assets       []PodAsset
	NeedsRestart int
}

// PodAsset is a single asset row within a pod.
type PodAsset struct {
	Hostname        string
	MachineID       string
	OS              string
	AgentVersion    string
	NeedsRestarting bool
}

// GetTopologyIndex renders the /topology page.
// Query params: env=<environment name/value>  svc=<service name/value>
func GetTopologyIndex(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tm := models.NewTopologyManager(db)

		var hasPatterns bool
		if err := db.QueryRowContext(c.Request.Context(), `SELECT EXISTS (SELECT 1 FROM topology_patterns)`).Scan(&hasPatterns); err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		envs, err := tm.ListEnvironmentNames()
		if err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}
		svcs, err := tm.ListServiceNames()
		if err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		envParam := c.Query("env")
		svcParam := c.Query("svc")

		var selectedEnv *models.EnvironmentName
		for i := range envs {
			if envs[i].Name == envParam || envs[i].MatchValue == envParam {
				selectedEnv = &envs[i]
				break
			}
		}

		// Only services associated with the selected environment are offered.
		// Resolving selectedSvc from the filtered slice also drops a stale ?svc=
		// carried over from another environment.
		if selectedEnv != nil {
			filtered := make([]models.ServiceName, 0, len(svcs))
			for _, s := range svcs {
				if slices.Contains(s.EnvironmentIDs, int64(selectedEnv.ID)) {
					filtered = append(filtered, s)
				}
			}
			svcs = filtered
		} else {
			svcs = nil
		}

		var selectedSvc *models.ServiceName
		for i := range svcs {
			if svcs[i].Name == svcParam || svcs[i].MatchValue == svcParam {
				selectedSvc = &svcs[i]
				break
			}
		}

		view := TopologyView{
			Environments: envs,
			Services:     svcs,
			SelectedEnv:  selectedEnv,
			SelectedSvc:  selectedSvc,
			HasPatterns:  hasPatterns,
		}

		page := gin.H{}
		if !hasPatterns {
			page["view"] = view
			render(c, "topology.html", page)
			return
		}
		if selectedEnv == nil || selectedSvc == nil {
			view.SelectionRequired = true
			page["view"] = view
			render(c, "topology.html", page)
			return
		}

		rows, err := db.QueryContext(c.Request.Context(), `
			SELECT a.hostname, a.machine_id, `+models.AssetPod+`, COALESCE(a.agent_version, ''), COALESCE(a.os, ''),
			       COALESCE(a.needs_restarting, false)
			FROM assets a `+models.AssetTopologyJoins+`
			WHERE a.is_active AND env.match_value = $1 AND svc.match_value = $2
			ORDER BY 3 NULLS LAST, a.hostname`, selectedEnv.MatchValue, selectedSvc.MatchValue)
		if err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}
		defer rows.Close()

		podMap := map[string]*PodView{}
		var podOrder []string
		var outOfTopology []PodAsset

		for rows.Next() {
			var asset PodAsset
			var podID sql.NullString
			if err := rows.Scan(&asset.Hostname, &asset.MachineID, &podID, &asset.AgentVersion, &asset.OS,
				&asset.NeedsRestarting); err != nil {
				renderError(c, http.StatusInternalServerError, err)
				return
			}

			if !podID.Valid {
				outOfTopology = append(outOfTopology, asset)
				continue
			}

			pid := podID.String
			if !selectedSvc.HasPods {
				pid = "Default"
			}

			if _, exists := podMap[pid]; !exists {
				podMap[pid] = &PodView{PodID: pid}
				podOrder = append(podOrder, pid)
			}
			pv := podMap[pid]
			pv.Assets = append(pv.Assets, asset)
			if asset.NeedsRestarting {
				pv.NeedsRestart++
			}
		}
		if err := rows.Err(); err != nil {
			renderError(c, http.StatusInternalServerError, err)
			return
		}

		pods := make([]PodView, 0, len(podOrder))
		totalAssets := len(outOfTopology)
		totalNeedsRestart := 0
		for _, pid := range podOrder {
			pv := *podMap[pid]
			totalAssets += len(pv.Assets)
			totalNeedsRestart += pv.NeedsRestart
			pods = append(pods, pv)
		}

		view.Pods = pods
		view.OutOfTopology = outOfTopology
		view.TotalAssets = totalAssets
		view.TotalNeedsRestart = totalNeedsRestart

		page["view"] = view
		render(c, "topology.html", page)
	}
}
