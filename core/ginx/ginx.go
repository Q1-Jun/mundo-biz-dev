package ginx

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/auth"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/ginx/rdsx"
	"github.com/yuuki798/TimerMe3/core/middleware/cors"
	"github.com/yuuki798/TimerMe3/core/miniox"
	"github.com/yuuki798/TimerMe3/internal/initial"
	"github.com/yuuki798/TimerMe3/internal/router"
	"log"
)

func GinInit() *gin.Engine {
	r := gin.Default()
	dbx.InitDB()
	rdsx.InitCache()

	r.Use(cors.Middleware())
	router.GenerateRouters(r)

	ok := miniox.MinioInit()
	if !ok {
		log.Println("MinIO client initialization failed")
	}
	//download_handler.LimitInit()
	//download_handler.RequestInit()
	//grpc已经集成到gateway中
	//err := grpc.InitPointClient(config.GetConfig().PointsServerAddr)
	//if err != nil {
	//	log.Println("grpc client initialization failed")
	//}
	//log.Println(auth.JwtSecret)
	auth.InitSecret()

	//Init websocket manager(Necolo007废案)
	//go websocket.Manager.Run()

	// todo commit的时候取消注释
	initial.InitGatewayClient(r)
	//chat.InitChat(r)
	initial.InitFeishuClientGlobal()

	return r
}
