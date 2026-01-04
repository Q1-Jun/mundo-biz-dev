package web

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/yuuki798/TimerMe3/core/auth"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/util"
)

// JWTAuthMiddleware 是一个Gin中间件，用于验证JWT token
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			token = c.Query("token")
			if token == "" {
				libx.Err(c, util.UnAuthorizedError, "需要Token", nil)
				c.Abort()
				return
			}
		} else if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		} else {
			libx.Err(c, util.UnAuthorizedError, "无效的token格式", nil)
			c.Abort()
			return
		}

		claims, err := auth.ParseToken(token)
		if err != nil {
			if errors.Is(err, jwt.ErrTokenExpired) {
				libx.Err(c, util.TokenExpiredError, "过期的token", err)
			} else {
				libx.Err(c, util.UnAuthorizedError, "无效的token", err)
			}
			c.Abort()
			return
		}

		BearerToken := "Bearer " + token
		// 将用户信息存储在上下文中，以便后续处理使用
		c.Set("token", BearerToken)
		c.Set("uid", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)

		c.Next()
	}
}
