package v1

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/internal/testdb"
	"github.com/txlog/server/models"
)

// TestGetAssetsUsingPackageVersion covers which machines run a build: after an
// upgrade, after a downgrade, with two builds installed side by side (as the
// kernel is) and after a removal.
func TestGetAssetsUsingPackageVersion(t *testing.T) {
	db := testdb.Open(t)
	defer db.Close()
	cveTestCleanup(t, db)
	defer cveTestCleanup(t, db)

	const pkg = "pkgtest-lib"
	base := time.Now().AddDate(0, 0, -10)
	cveTestAsset(t, db, "cve-test-pkg-upgraded", "", true, base, []cveTestItem{
		{1, "Install", pkg, "1.0"}, {2, "Upgrade", pkg, "2.0"}, {2, "Upgraded", pkg, "1.0"},
	})
	cveTestAsset(t, db, "cve-test-pkg-downgraded", "", true, base, []cveTestItem{
		{1, "Install", pkg, "2.0"}, {2, "Downgrade", pkg, "1.0"}, {2, "Downgraded", pkg, "2.0"},
	})
	cveTestAsset(t, db, "cve-test-pkg-both", "", true, base, []cveTestItem{
		{1, "Install", pkg, "1.0"}, {2, "Install", pkg, "2.0"},
	})
	cveTestAsset(t, db, "cve-test-pkg-removed", "", true, base, []cveTestItem{
		{1, "Install", pkg, "2.0"}, {2, "Removed", pkg, "2.0"},
	})

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/v1/packages/:name/:version/:release/assets", GetAssetsUsingPackageVersion(db))

	for version, want := range map[string][]string{
		"1.0": {"cve-test-pkg-both", "cve-test-pkg-downgraded"},
		"2.0": {"cve-test-pkg-both", "cve-test-pkg-upgraded"},
	} {
		req, _ := http.NewRequest("GET", "/v1/packages/"+pkg+"/"+version+"/1.el9/assets", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("version %s: status %d: %s", version, w.Code, w.Body)
		}
		var assets []models.AssetInfo
		if err := json.Unmarshal(w.Body.Bytes(), &assets); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, a := range assets {
			got = append(got, a.MachineID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("version %s: got %v, want %v", version, got, want)
		}
	}
}
