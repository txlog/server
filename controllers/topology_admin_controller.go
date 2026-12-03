package controllers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/txlog/server/models"
)

// PostAdminTopologyCreatePattern creates a hostname template from the form
// fields template and display_order.
func PostAdminTopologyCreatePattern(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		template := c.PostForm("template")
		if template == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "template is required"})
			return
		}
		if order, ok := formInt(c, "display_order"); ok {
			err := models.NewTopologyManager(db).CreatePattern(template, order)
			adminDone(c, err, http.StatusBadRequest, "topology_saved")
		}
	}
}

// PostAdminTopologyUpdatePattern updates the template with the form field id.
func PostAdminTopologyUpdatePattern(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := formInt(c, "id")
		if !ok {
			return
		}
		if order, ok := formInt(c, "display_order"); ok {
			err := models.NewTopologyManager(db).UpdatePattern(id, c.PostForm("template"), order)
			adminDone(c, err, http.StatusBadRequest, "topology_saved")
		}
	}
}

func PostAdminTopologyDeletePattern(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if id, ok := formInt(c, "id"); ok {
			adminDone(c, models.NewTopologyManager(db).DeletePattern(id), http.StatusInternalServerError, "topology_deleted")
		}
	}
}

// GetAdminTopologyPreview compiles ?template and lists the hostnames it
// matches, for the live preview in the admin panel.
func GetAdminTopologyPreview(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		template := c.Query("template")
		if template == "" {
			c.JSON(http.StatusOK, gin.H{"hostnames": []string{}, "compiled": ""})
			return
		}

		tm := models.NewTopologyManager(db)
		res, err := tm.CompileTemplate(template)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		hostnames, err := tm.PreviewPattern(res.CompiledPattern)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"compiled": res.CompiledPattern, "hostnames": hostnames, "count": len(hostnames)})
	}
}

// GetAdminTopologyPreviewMatch lists the hostnames ?match_value would select,
// for the live preview of an environment or service.
func GetAdminTopologyPreviewMatch(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		matchValue := c.Query("match_value")
		if matchValue == "" {
			c.JSON(http.StatusOK, gin.H{"hostnames": []string{}, "count": 0})
			return
		}
		hostnames, err := models.NewTopologyManager(db).PreviewMatchValue(matchValue)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"hostnames": hostnames, "count": len(hostnames)})
	}
}

func PostAdminTopologyCreateEnvironment(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		matchValue, name := c.PostForm("match_value"), c.PostForm("name")
		if matchValue == "" || name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "match_value and name are required"})
			return
		}
		_, err := models.NewTopologyManager(db).CreateEnvironmentName(matchValue, name)
		adminDone(c, err, http.StatusBadRequest, "topology_saved")
	}
}

func PostAdminTopologyDeleteEnvironment(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if id, ok := formInt(c, "id"); ok {
			adminDone(c, models.NewTopologyManager(db).DeleteEnvironmentName(id), http.StatusInternalServerError, "topology_deleted")
		}
	}
}

func PostAdminTopologyCreateService(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		matchValue, name := c.PostForm("match_value"), c.PostForm("name")
		if matchValue == "" || name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "match_value and name are required"})
			return
		}
		envIDs, err := parseEnvironmentIDs(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		_, err = models.NewTopologyManager(db).CreateServiceName(matchValue, name, c.PostForm("has_pods") == "on", envIDs)
		adminDone(c, err, http.StatusBadRequest, "topology_saved")
	}
}

func PostAdminTopologyUpdateService(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := formInt(c, "id")
		if !ok {
			return
		}
		envIDs, err := parseEnvironmentIDs(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		err = models.NewTopologyManager(db).UpdateServiceName(id, c.PostForm("match_value"), c.PostForm("name"), c.PostForm("has_pods") == "on", envIDs)
		adminDone(c, err, http.StatusBadRequest, "topology_saved")
	}
}

func PostAdminTopologyDeleteService(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if id, ok := formInt(c, "id"); ok {
			adminDone(c, models.NewTopologyManager(db).DeleteServiceName(id), http.StatusInternalServerError, "topology_deleted")
		}
	}
}

// parseEnvironmentIDs reads the environment_ids checkbox group. A service must
// belong to at least one environment, otherwise it can never be selected on
// /topology.
func parseEnvironmentIDs(c *gin.Context) ([]int, error) {
	raw := c.PostFormArray("environment_ids")
	if len(raw) == 0 {
		return nil, errors.New("at least one environment is required")
	}
	envIDs := make([]int, 0, len(raw))
	for _, s := range raw {
		id, err := strconv.Atoi(s)
		if err != nil {
			return nil, errors.New("invalid environment id: " + s)
		}
		envIDs = append(envIDs, id)
	}
	return envIDs, nil
}
