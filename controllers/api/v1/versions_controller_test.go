package v1

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetVersions_ReturnsVersion(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	expectedVersion := "1.0.0"
	router.GET("/v1/version", GetVersions(expectedVersion))

	req, _ := http.NewRequest("GET", "/v1/version", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["version"] != expectedVersion {
		t.Errorf("Expected version %s, got %s", expectedVersion, response["version"])
	}
}
