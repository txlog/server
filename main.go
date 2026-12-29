package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/joho/godotenv/autoload"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/txlog/server/auth"
	"github.com/txlog/server/controllers"
	v1API "github.com/txlog/server/controllers/api/v1"
	"github.com/txlog/server/database"
	_ "github.com/txlog/server/docs"
	"github.com/txlog/server/middleware"
	"github.com/txlog/server/models"
	"github.com/txlog/server/scheduler"
	"github.com/txlog/server/util"
	"github.com/txlog/server/version"
)

//go:embed images
var staticFiles embed.FS

//go:embed static
var staticCSSFiles embed.FS

//go:embed templates/*
var templateFS embed.FS

// @title						Txlog Server
// @version					v1
// @description				The centralized system that stores transaction data
// @termsOfService				https://github.com/txlog
// @contact.name				Txlog repository issues
// @contact.url				https://github.com/txlog/server/issues
// @license.name				MIT License
// @license.url				https://github.com/txlog/.github/blob/main/profile/LICENSE.md
//
// @securityDefinitions.apikey	ApiKeyAuth
// @in							header
// @name						X-API-Key
// @description				API key authentication for /v1 endpoints. Generate your API key in the admin panel at /admin

// initLogger installs the process-wide slog handler, writing text to stdout at
// the level named by LOG_LEVEL. An unset or unrecognised value means INFO.
func initLogger() {
	level := slog.LevelInfo
	_ = level.UnmarshalText([]byte(os.Getenv("LOG_LEVEL"))) // leaves INFO on error
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
}

func main() {
	initLogger()

	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	db := database.ConnectDatabase()

	tm := models.NewTopologyManager(db)
	if count, err := tm.SyncCompiledPatterns(); err != nil {
		slog.Error("Failed to sync compiled topology patterns at startup: " + err.Error())
	} else if count > 0 {
		slog.Info(fmt.Sprintf("Topology: %d patterns synchronized with the current template engine.", count))
	} else {
		slog.Info("Topology: all patterns are up to date.")
	}

	scheduler.StartScheduler(db)

	oidcService, err := auth.NewOIDCService(db)
	if err != nil {
		slog.Error("Failed to initialize OIDC service: " + err.Error())
		os.Exit(1)
	}

	ldapService, err := auth.NewLDAPService(db)
	if err != nil {
		slog.Error("Failed to initialize LDAP service: " + err.Error())
		os.Exit(1)
	}

	authEnabled := oidcService != nil || ldapService != nil
	if oidcService != nil {
		slog.Info("OIDC authentication enabled")
	}
	if ldapService != nil {
		slog.Info("LDAP authentication enabled")
	}
	if authEnabled {
		slog.Info("API key authentication required for /v1 endpoints")
	} else {
		slog.Info("No authentication configured - API endpoints accessible without API key")
	}

	r := gin.Default()
	if err := r.SetTrustedProxies(nil); err != nil {
		slog.Error("Failed to configure trusted proxies: " + err.Error())
	}
	r.Use(func(c *gin.Context) {
		c.SetSameSite(http.SameSiteLaxMode)
		c.Next()
	})
	r.Use(templateContext(oidcService != nil, ldapService != nil))
	if authEnabled {
		r.Use(middleware.AuthMiddleware(db))
	}

	funcMap := util.TemplateFuncMap()

	// A source tree serves templates and assets from disk, so Air reloads them;
	// a container has no templates/ and uses the embedded copies.
	if _, err := os.Stat("templates"); err != nil {
		tmpl := template.Must(template.New("any").Funcs(funcMap).ParseFS(templateFS, "templates/*.html"))
		r.SetHTMLTemplate(tmpl)

		fsys, _ := fs.Sub(staticFiles, "images")
		r.StaticFS("/images", http.FS(fsys))

		cssFsys, _ := fs.Sub(staticCSSFiles, "static/css")
		r.StaticFS("/css", http.FS(cssFsys))
	} else {
		r.SetFuncMap(funcMap)
		r.LoadHTMLGlob("templates/*.html")
		r.Static("/images", "./images")
		r.Static("/css", "./static/css")
	}

	// Liveness and readiness probe: Kubernetes reads only the status code.
	r.GET("/health", func(c *gin.Context) {
		if err := db.PingContext(c.Request.Context()); err != nil {
			// The reason names the database host, so it stays out of this
			// unauthenticated response.
			slog.Error("Health check failed: " + err.Error())
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.NoRoute(controllers.Get404)

	if authEnabled {
		r.GET("/login", controllers.GetLogin(oidcService, ldapService))
		r.POST("/auth/logout", controllers.PostLogout(db))
	}
	if oidcService != nil {
		r.POST("/auth/login", controllers.PostLogin(oidcService))
		r.GET("/auth/callback", controllers.GetCallback(oidcService, db))
	}

	if ldapService != nil {
		r.POST("/auth/ldap/login", controllers.PostLDAPLogin(ldapService, db))
	}

	r.GET("/", controllers.GetRootIndex(db))
	r.GET("/assets", controllers.GetAssetsIndex(db))
	r.GET("/packages", controllers.GetPackagesIndex(db))
	r.GET("/topology", controllers.GetTopologyIndex(db))

	adminGroup := r.Group("/admin")
	if authEnabled {
		adminGroup.Use(middleware.AdminMiddleware())
	}
	{
		adminGroup.GET("", controllers.GetAdminIndex(db))
		adminGroup.POST("/migrations/run", controllers.PostAdminRunMigrations(db))
		adminGroup.POST("/migrations/run_osv_update", controllers.PostAdminRunOSVUpdate(db))
		adminGroup.POST("/migrations/reset_osv", controllers.PostAdminResetOSV(db))
		adminGroup.POST("/cleanup/inactive-assets", controllers.PostAdminCleanupInactiveAssets(db))
		adminGroup.DELETE("/assets/:machine_id", controllers.DeleteMachineID(db))
		adminGroup.GET("/topology/preview", controllers.GetAdminTopologyPreview(db))
		adminGroup.GET("/topology/preview-match", controllers.GetAdminTopologyPreviewMatch(db))
		adminGroup.POST("/topology/patterns", controllers.PostAdminTopologyCreatePattern(db))
		adminGroup.POST("/topology/patterns/update", controllers.PostAdminTopologyUpdatePattern(db))
		adminGroup.POST("/topology/patterns/delete", controllers.PostAdminTopologyDeletePattern(db))
		adminGroup.POST("/topology/environments", controllers.PostAdminTopologyCreateEnvironment(db))
		adminGroup.POST("/topology/environments/delete", controllers.PostAdminTopologyDeleteEnvironment(db))
		adminGroup.POST("/topology/services", controllers.PostAdminTopologyCreateService(db))
		adminGroup.POST("/topology/services/update", controllers.PostAdminTopologyUpdateService(db))
		adminGroup.POST("/topology/services/delete", controllers.PostAdminTopologyDeleteService(db))

		if authEnabled {
			adminGroup.POST("/update", controllers.PostAdminUpdateUser(db))
			adminGroup.POST("/delete", controllers.PostAdminDeleteUser(db))
			adminGroup.POST("/apikeys/create", controllers.PostAdminCreateAPIKey(db))
			adminGroup.POST("/apikeys/revoke", controllers.PostAdminRevokeAPIKey(db))
			adminGroup.POST("/apikeys/delete", controllers.DeleteAdminAPIKey(db))
		}
	}
	r.GET("/assets/:machine_id", controllers.GetMachineID(db))
	r.GET("/executions/:execution_id", controllers.GetExecutionID(db))
	r.GET("/license", controllers.GetLicensesIndex)
	r.GET("/analytics/progression", controllers.GetPackagesByWeekIndex(db))
	r.GET("/api/packages-by-month", controllers.GetPackagesByMonth(db))
	r.GET("/packages/:name", controllers.GetPackageByName(db))

	r.GET("/analytics/anomalies", controllers.GetAnalyticsAnomalies)
	r.GET("/analytics/security", controllers.GetAnalyticsSecurity)

	r.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerfiles.Handler,
		ginSwagger.PersistAuthorization(true),
		ginSwagger.DocExpansion("none"),
		ginSwagger.DefaultModelsExpandDepth(-1),
	))

	v1Group := r.Group("/v1")
	if authEnabled {
		v1Group.Use(middleware.APIKeyMiddleware(db))
	}
	{
		v1Group.GET("/version", v1API.GetVersions(version.Version))

		v1Group.GET("/transactions/ids", v1API.GetTransactionIDs(db))
		v1Group.POST("/transactions", v1API.PostTransactions(db))
		v1Group.POST("/executions", v1API.PostExecutions(db))

		v1Group.GET("/assets/requiring-restart", v1API.GetAssetsRequiringRestart(db))

		v1Group.GET("/packages/:name/:version/:release/assets", v1API.GetAssetsUsingPackageVersion(db))

		v1Group.GET("/reports/monthly", v1API.GetMonthlyReport(db))
		v1Group.GET("/reports/anomalies", v1API.GetAnomalies(db))
		v1Group.GET("/reports/fixed-vulnerabilities", v1API.GetFixedVulnerabilities(db))

		v1Group.GET("/machines/ids", v1API.GetMachineIDs(db))
		v1Group.GET("/machines", v1API.GetMachines(db))
		v1Group.GET("/executions", v1API.GetExecutions(db))
		v1Group.GET("/transactions", v1API.GetTransactions(db))
		v1Group.GET("/items/ids", v1API.GetItemIDs(db))
		v1Group.GET("/items", v1API.GetItems(db))
		v1Group.GET("/vulnerabilities", v1API.GetTransactionVulnerabilities(db))
		v1Group.GET("/vulnerabilities/:cve/assets", v1API.GetCVEAssets(db))
	}

	if err := r.Run(); err != nil {
		slog.Error("Server terminated: " + err.Error())
		os.Exit(1)
	}
}

// templateContext gives every page the server settings shown on the admin
// page, as "env", and which sign-in methods are on.
func templateContext(oidcEnabled, ldapEnabled bool) gin.HandlerFunc {
	mask := func(secret string) string {
		if secret == "" {
			return ""
		}
		return "********"
	}
	env := map[string]string{
		"instance":                 os.Getenv("INSTANCE"),
		"logLevel":                 os.Getenv("LOG_LEVEL"),
		"ginMode":                  os.Getenv("GIN_MODE"),
		"port":                     os.Getenv("PORT"),
		"pgsqlHost":                os.Getenv("PGSQL_HOST"),
		"pgsqlPort":                os.Getenv("PGSQL_PORT"),
		"pgsqlUser":                os.Getenv("PGSQL_USER"),
		"pgsqlDb":                  os.Getenv("PGSQL_DB"),
		"pgsqlPassword":            mask(os.Getenv("PGSQL_PASSWORD")),
		"pgsqlSslmode":             os.Getenv("PGSQL_SSLMODE"),
		"cronRetentionDays":        scheduler.Setting("CRON_RETENTION_DAYS"),
		"cronRetentionExpression":  scheduler.Setting("CRON_RETENTION_EXPRESSION"),
		"cronStatisticsExpression": scheduler.Setting("CRON_STATS_EXPRESSION"),
		"cronOsvExpression":        scheduler.Setting("CRON_OSV_EXPRESSION"),
		"oidcIssuerUrl":            os.Getenv("OIDC_ISSUER_URL"),
		"oidcClientId":             os.Getenv("OIDC_CLIENT_ID"),
		"oidcClientSecret":         mask(os.Getenv("OIDC_CLIENT_SECRET")),
		"oidcRedirectUrl":          os.Getenv("OIDC_REDIRECT_URL"),
		"ldapHost":                 os.Getenv("LDAP_HOST"),
		"ldapPort":                 os.Getenv("LDAP_PORT"),
		"ldapUseTls":               os.Getenv("LDAP_USE_TLS"),
		"ldapBindDn":               os.Getenv("LDAP_BIND_DN"),
		"ldapBindPassword":         mask(os.Getenv("LDAP_BIND_PASSWORD")),
		"ldapBaseDn":               os.Getenv("LDAP_BASE_DN"),
		"ldapUserFilter":           os.Getenv("LDAP_USER_FILTER"),
		"ldapAdminGroup":           os.Getenv("LDAP_ADMIN_GROUP"),
		"ldapViewerGroup":          os.Getenv("LDAP_VIEWER_GROUP"),
		"ldapGroupFilter":          os.Getenv("LDAP_GROUP_FILTER"),
	}

	return func(c *gin.Context) {
		requestEnv := maps.Clone(env)
		requestEnv["latestVersion"] = version.Latest()
		c.Set("env", requestEnv)
		c.Set("oidc_enabled", oidcEnabled)
		c.Set("ldap_enabled", ldapEnabled)
		c.Next()
	}
}
