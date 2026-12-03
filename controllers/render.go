package controllers

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// render executes a page template. Pages share header.html, which reads the
// request and the signed-in user through .Context.
func render(c *gin.Context, name string, data gin.H) {
	data["Context"] = c
	c.HTML(http.StatusOK, name, data)
}

// renderError logs err and shows it on the error page.
func renderError(c *gin.Context, status int, err error) {
	slog.Error(c.Request.Method + " " + c.Request.URL.Path + ": " + err.Error())
	c.HTML(status, "500.html", gin.H{"error": err.Error()})
}

// pageParam returns the 1-based page number in ?page, defaulting to 1.
func pageParam(c *gin.Context) int {
	if p, err := strconv.Atoi(c.Query("page")); err == nil && p > 0 {
		return p
	}
	return 1
}
