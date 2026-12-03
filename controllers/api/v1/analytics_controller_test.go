package v1

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/internal/testdb"
	"github.com/txlog/server/models"
)

func TestGetAnomalies_RapidChange(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()

	const machineID, hostname = "analytics-test-rapid", "analytics-test-rapid-host"
	cleanup := func() {
		for _, table := range []string{"transaction_items", "transactions"} {
			if _, err := db.Exec(`DELETE FROM `+table+` WHERE machine_id = $1`, machineID); err != nil {
				t.Error(err)
			}
		}
	}
	cleanup()
	defer cleanup()

	day := time.Now().Truncate(24 * time.Hour).Add(time.Hour)
	for i := range 4 {
		if _, err := db.Exec(`
			INSERT INTO transactions (transaction_id, machine_id, hostname, begin_time, end_time)
			VALUES ($1, $2, $3, $4, $4)`, i+1, machineID, hostname, day.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatalf("Failed to insert transaction: %v", err)
		}
		if _, err := db.Exec(`
			INSERT INTO transaction_items (transaction_id, machine_id, action, package, version, release, arch)
			VALUES ($1, $2, 'Upgrade', 'openssl', $3, '1.el9', 'x86_64')`, i+1, machineID, fmt.Sprintf("3.0.%d", i)); err != nil {
			t.Fatalf("Failed to insert item: %v", err)
		}
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/v1/reports/anomalies", GetAnomalies(db))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/reports/anomalies?days=7", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var result models.AnomalyReport
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}
	for _, a := range result.Anomalies {
		if a.Type == models.AnomalyRapidChange && a.MachineID == machineID {
			return
		}
	}
	t.Errorf("Expected a rapid_change anomaly for %s, got %+v", machineID, result.Anomalies)
}

func TestGetAnomalies_InvalidDays(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/v1/reports/anomalies", GetAnomalies(db))

	tests := []struct {
		name string
		days string
	}{
		{"zero", "0"},
		{"negative", "-1"},
		{"too large", "91"},
		{"not a number", "abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/v1/reports/anomalies?days="+tt.days, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("Expected status 400 for days=%s, got %d", tt.days, w.Code)
			}
		})
	}
}

func TestGetAnomalies_InvalidSeverity(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/v1/reports/anomalies", GetAnomalies(db))

	req, _ := http.NewRequest("GET", "/v1/reports/anomalies?severity=invalid", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestGetAnomalies_ResponseStructure(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/v1/reports/anomalies", GetAnomalies(db))

	req, _ := http.NewRequest("GET", "/v1/reports/anomalies?days=7", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}

	var rawResponse map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &rawResponse); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	// Verify required fields exist
	requiredFields := []string{"time_window", "anomalies", "summary"}
	for _, field := range requiredFields {
		if _, exists := rawResponse[field]; !exists {
			t.Errorf("Expected field '%s' to exist in response", field)
		}
	}

	// Verify summary structure
	summary, ok := rawResponse["summary"].(map[string]any)
	if !ok {
		t.Fatal("Expected summary to be an object")
	}

	summaryFields := []string{"total_count", "by_type", "by_severity", "affected_hosts"}
	for _, field := range summaryFields {
		if _, exists := summary[field]; !exists {
			t.Errorf("Expected field '%s' to exist in summary", field)
		}
	}
}
