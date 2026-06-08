package router

import (
	"github.com/cngamesdk/shortlink/api"
	"github.com/cngamesdk/shortlink/middleware"
	"github.com/gin-gonic/gin"
)

func Setup() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Trace())
	r.Use(middleware.RequestLog())

	// 302跳转（公开接口，不需要认证）
	r.GET("/:code", api.RedirectHandler)

	// 管理API
	admin := r.Group("/api/shortlink")
	{
		admin.POST("/create", api.Create)
		admin.POST("/list", api.List)
		admin.POST("/update", api.Update)
		admin.POST("/detail", api.Detail)
		admin.POST("/delete", api.Delete)
	}

	return r
}
