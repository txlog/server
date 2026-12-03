package vulnerabilities

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
)

type osvQueryBatch struct {
	Queries []osvQuery `json:"queries"`
}

type osvQuery struct {
	Package osvPackage `json:"package"`
	Version string     `json:"version"`
}

type osvPackage struct {
	Name      string `json:"name"`
	Ecosystem string `json:"ecosystem,omitempty"`
}

type osvBatchResponse struct {
	Results []osvResult `json:"results"`
}

type osvResult struct {
	Vulns []osvVuln `json:"vulns,omitempty"`
}

// osvSeverity represents a CVSS severity entry from the OSV API.
type osvSeverity struct {
	Type  string `json:"type"`
	Score string `json:"score"` // CVSS vector string, e.g. "CVSS:3.1/AV:N/AC:L/..."
}

// osvDatabaseSpecific holds distribution-specific fields (e.g. AlmaLinux, Rocky).
type osvDatabaseSpecific struct {
	Severity string `json:"severity,omitempty"` // e.g. "Important", "Critical"
}

type osvVuln struct {
	ID               string              `json:"id"`
	Summary          string              `json:"summary,omitempty"`
	Details          string              `json:"details,omitempty"`
	ModifiedAt       time.Time           `json:"modified,omitempty"`
	Published        time.Time           `json:"published,omitempty"`
	Upstream         []string            `json:"upstream,omitempty"` // e.g. the CVEs an ALSA/RLSA/RHSA advisory covers
	Severity         []osvSeverity       `json:"severity,omitempty"`
	DatabaseSpecific osvDatabaseSpecific `json:"database_specific,omitempty"`
}

// severityAndScore determines the severity label and numeric CVSS score
// from structured OSV data, falling back to text matching as a last resort.
func (v *osvVuln) severityAndScore() (severity string, cvssScore float64) {
	for _, s := range v.Severity {
		if strings.HasPrefix(s.Score, "CVSS:3") {
			cvssScore = max(cvssScore, parseCVSSScore(s.Score))
		}
	}

	// AlmaLinux and Rocky Linux grade advisories in database_specific.
	if v.DatabaseSpecific.Severity != "" {
		dbSev := strings.ToUpper(v.DatabaseSpecific.Severity)
		switch dbSev {
		case "CRITICAL":
			severity = "CRITICAL"
		case "IMPORTANT", "HIGH":
			severity = "HIGH"
		case "MODERATE", "MEDIUM":
			severity = "MEDIUM"
		case "LOW":
			severity = "LOW"
		}
	}

	if severity == "" && cvssScore > 0 {
		switch {
		case cvssScore >= 9.0:
			severity = "CRITICAL"
		case cvssScore >= 7.0:
			severity = "HIGH"
		case cvssScore >= 4.0:
			severity = "MEDIUM"
		default:
			severity = "LOW"
		}
	}

	if severity == "" {
		summaryUpper := strings.ToUpper(v.Summary)
		detailsUpper := strings.ToUpper(v.Details)

		switch {
		case strings.Contains(summaryUpper, "CRITICAL") || strings.Contains(detailsUpper, "CRITICAL"):
			severity = "CRITICAL"
			if cvssScore == 0 {
				cvssScore = 9.5
			}
		case strings.Contains(summaryUpper, "IMPORTANT") || strings.Contains(summaryUpper, "HIGH") || strings.Contains(detailsUpper, "HIGH"):
			severity = "HIGH"
			if cvssScore == 0 {
				cvssScore = 8.0
			}
		case strings.Contains(summaryUpper, "MODERATE") || strings.Contains(summaryUpper, "MEDIUM") || strings.Contains(detailsUpper, "MEDIUM"):
			severity = "MEDIUM"
			if cvssScore == 0 {
				cvssScore = 5.5
			}
		case strings.Contains(summaryUpper, "LOW") || strings.Contains(detailsUpper, "LOW"):
			severity = "LOW"
			if cvssScore == 0 {
				cvssScore = 3.0
			}
		default:
			severity = "UNKNOWN"
		}
	}

	return severity, cvssScore
}

// parseCVSSScore approximates the CVSS 3.x base score of a vector such as
// CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H. It ignores that a changed
// scope raises the weight of PR:L and PR:H.
func parseCVSSScore(vector string) float64 {
	parts := strings.Split(vector, "/")
	if len(parts) < 2 {
		return 0
	}

	metrics := make(map[string]string)
	for _, p := range parts[1:] { // skip "CVSS:3.x"
		kv := strings.SplitN(p, ":", 2)
		if len(kv) == 2 {
			metrics[kv[0]] = kv[1]
		}
	}

	av := map[string]float64{"N": 0.85, "A": 0.62, "L": 0.55, "P": 0.20}
	ac := map[string]float64{"L": 0.77, "H": 0.44}
	pr := map[string]float64{"N": 0.85, "L": 0.62, "H": 0.27}
	ui := map[string]float64{"N": 0.85, "R": 0.62}
	cia := map[string]float64{"H": 0.56, "L": 0.22, "N": 0.0}

	avVal := av[metrics["AV"]]
	acVal := ac[metrics["AC"]]
	prVal := pr[metrics["PR"]]
	uiVal := ui[metrics["UI"]]
	cVal := cia[metrics["C"]]
	iVal := cia[metrics["I"]]
	aVal := cia[metrics["A"]]

	// ISS (Impact Sub-Score)
	iss := 1 - ((1 - cVal) * (1 - iVal) * (1 - aVal))
	if iss <= 0 {
		return 0
	}

	exploitability := 8.22 * avVal * acVal * prVal * uiVal

	var impact float64
	if metrics["S"] == "C" {
		impact = 7.52*(iss-0.029) - 3.25*math.Pow(iss-0.02, 15)
	} else {
		impact = 6.42 * iss
	}

	if impact <= 0 {
		return 0
	}

	var score float64
	if metrics["S"] == "C" {
		score = math.Min(1.08*(impact+exploitability), 10.0)
	} else {
		score = math.Min(impact+exploitability, 10.0)
	}

	return math.Ceil(score*10) / 10
}

func fetchOSVBatch(queries []osvQuery) (*osvBatchResponse, error) {
	batchPayload := osvQueryBatch{Queries: queries}
	jsonData, err := json.Marshal(batchPayload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", "https://api.osv.dev/v1/querybatch", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OSV querybatch returned %s", resp.Status)
	}

	var batchResp osvBatchResponse
	err = json.NewDecoder(resp.Body).Decode(&batchResp)
	if err != nil {
		return nil, err
	}

	return &batchResp, nil
}

func fetchOSVVuln(id string) (*osvVuln, error) {
	url := "https://api.osv.dev/v1/vulns/" + id
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OSV returned %s for %s", resp.Status, id)
	}

	var vuln osvVuln
	err = json.NewDecoder(resp.Body).Decode(&vuln)
	if err != nil {
		return nil, err
	}

	return &vuln, nil
}
