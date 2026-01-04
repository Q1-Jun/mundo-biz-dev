package customer_chat

//
//import (
//	"github.com/gin-gonic/gin"
//	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
//	"github.com/yuuki798/TimerMe3/core/ginx/rdsx"
//	"github.com/yuuki798/TimerMe3/internal/util/wsutil"
//)
//
//func CustomerServiceRouter(g *gin.RouterGroup) {
//	//g.GET("/ws/customer_service", CustomerServiceController)
//	//g.POST("/send_message", SendMessage)
//	//g.GET("/history", GetHistoryV2)
//
//	//controller := InjectDefault()
//	//group := g.Group("/customer_chat")
//	//group.GET("/ws", controller.CustomerWebSocket)
//	//group.GET("/history", controller.GetHistoryV2)
//	//group.GET("/group/list", controller.GetCustomerServiceGroupList)
//}
//func InjectDefault() *Controller {
//	webSocketManager := wsutil.NewWebSocketManager()
//	db := dbx.DB
//	rds := rdsx.Cache.GetRedis()
//	service := NewService(db, rds, webSocketManager)
//	controller := NewController(service)
//	return controller
//}
