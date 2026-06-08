package middleware

import (
	"github.com/cngamesdk/shortlink/global"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func Trace() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestId := c.GetHeader("X-Request-Id")
		if requestId == "" {
			requestId = uuid.New().String()
		}

		c.Set(global.CONFIG.Common.CtxRequestIdKey, requestId)
		c.Header("X-Request-Id", requestId)

		c.Next()
	}
}
