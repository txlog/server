package controllers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Get404 answers an unknown route: JSON under /v1, the not-found page
// elsewhere.
func Get404(c *gin.Context) {
	if strings.HasPrefix(c.Request.URL.Path, "/v1") {
		c.JSON(http.StatusNotFound, gin.H{"message": "API Resource not found"})
		return
	}
	c.HTML(http.StatusNotFound, "404.html", nil)
}

func GetLicensesIndex(c *gin.Context) {
	render(c, "license.html", gin.H{"title": "License"})
}

// GetAnalyticsAnomalies renders the anomaly page, which fetches its data from
// /v1/reports/anomalies.
func GetAnalyticsAnomalies(c *gin.Context) {
	render(c, "analytics_anomalies.html", gin.H{"title": "Anomaly Detection"})
}

// GetAnalyticsSecurity renders the security page, which fetches its data from
// the API.
func GetAnalyticsSecurity(c *gin.Context) {
	render(c, "analytics_security.html", gin.H{"title": "Security & Mitigations"})
}
