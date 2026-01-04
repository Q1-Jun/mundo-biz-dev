package initial

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	gatewaySdk "github.com/trancecho/mundo-gateway-sdk"
)

func InitGatewayClient(r *gin.Engine) {
	gateway := gatewaySdk.NewGatewayService(viper.GetString("service.name"),
		viper.GetString("gateway.myaddr"),
		"http",
		viper.GetString("gateway.url"),
		gatewaySdk.NewMyRedisTokenGetter(
			viper.GetString("redis.addr"),
			viper.GetString("redis.password"),
			viper.GetInt("redis.db")))
	gateway.HttpConn(r)
}
