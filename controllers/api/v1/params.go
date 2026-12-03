package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// limitOffset reads ?limit (default 100, at most 500) and ?offset (default 0).
func limitOffset(c *gin.Context) (limit, offset int) {
	limit = 100
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		limit = min(l, 500)
	}
	if o, err := strconv.Atoi(c.Query("offset")); err == nil && o > 0 {
		offset = o
	}
	return limit, offset
}
