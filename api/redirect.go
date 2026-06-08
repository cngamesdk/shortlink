package api

import (
	"net/http"

	"github.com/cngamesdk/shortlink/service"
	"github.com/gin-gonic/gin"
)

func RedirectHandler(c *gin.Context) {
	shortCode := c.Param("code")
	if shortCode == "" {
		c.Status(http.StatusNotFound)
		return
	}

	url, err := service.Redirect(c.Request.Context(), shortCode)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	// 异步记录点击
	service.RecordClick(
		shortCode,
		c.ClientIP(),
		c.Request.UserAgent(),
		c.Request.Referer(),
	)

	c.Redirect(http.StatusFound, url)
}
