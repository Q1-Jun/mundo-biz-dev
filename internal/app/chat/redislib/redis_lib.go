// Package redislib redis 库
package redislib

import (
	"github.com/redis/go-redis/v9"
	"github.com/yuuki798/TimerMe3/core/ginx/rdsx"
)

// GetClient 获取客户端
func GetClient() (c *redis.Client) {
	return rdsx.Cache.GetRedis()
}
