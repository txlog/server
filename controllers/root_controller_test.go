package controllers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/internal/testdb"
	"github.com/txlog/server/models"
	"github.com/txlog/server/util"
)

func TestGetRootIndex_ShowsReplacedHostname(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	defer cleanupAssetsControllerTestData(t, db)

	hostname := "assets-ctrl-test-dashboard"
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}
	defer tx.Rollback()
	for i, machineID := range []string{"assets-ctrl-test-dash-1", "assets-ctrl-test-dash-2"} {
		if err := models.UpsertAsset(tx, hostname, machineID, time.Now().Add(time.Duration(i)*time.Minute), nil); err != nil {
			t.Fatalf("UpsertAsset() failed: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("Failed to commit: %v", err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.SetFuncMap(util.TemplateFuncMap())
	router.LoadHTMLGlob("../templates/*.html")
	router.GET("/", GetRootIndex(db))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), hostname) {
		t.Errorf("Dashboard does not list %s among replaced hostnames", hostname)
	}
}
