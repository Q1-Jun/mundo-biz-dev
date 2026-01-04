package web

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/util"
)

// AdminMiddleware 这里代表只有admin才能访问的中间件
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if libx.GetRole(c) != "admin" {
			c.Abort()
			libx.Err(c, util.PermissionDeniedError, "需要管理员权限", nil)
			return
		}
		c.Next()
	}
}
