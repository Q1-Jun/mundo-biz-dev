package chat

import (
	"fmt"
	"github.com/yuuki798/TimerMe3/internal/app/chat/routers"
	"github.com/yuuki798/TimerMe3/internal/app/chat/task"
	"github.com/yuuki798/TimerMe3/internal/app/chat/ws"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func InitChat(g *gin.Engine) {
	//initConfig()
	initFile()

	// 初始化路由
	//routers.Init(router)
	routers.WebsocketInit()

	// 定时任务
	task.Init()

	// 服务注册
	task.ServerInit()
	go ws.StartWebSocket(g)

	// grpc
	//go grpcserver.Init()
	//go open()
	//httpPort := viper.GetString("app.httpPort")
	//_ = http.ListenAndServe(":"+httpPort, g)
}

// initFile 初始化日志
func initFile() {
	// Disable Console Color, you don't need console color when writing the logs to file.
	gin.DisableConsoleColor()

	// Logging to a file.
	logFile := viper.GetString("app.logFile")
	f, _ := os.Create(logFile)
	gin.DefaultWriter = io.MultiWriter(f)
}

//func initConfig() {
//	viper.SetConfigName("config/app")
//	viper.AddConfigPath(".")
//	err := viper.ReadInConfig()
//	if err != nil {
//		panic(fmt.Errorf("Fatal error config file: %s \n", err))
//	}
//	fmt.Println("config app:", viper.Get("app"))
//	fmt.Println("config redis:", viper.Get("redis"))
//
//}

func open() {
	time.Sleep(1000 * time.Millisecond)
	httpUrl := viper.GetString("app.httpUrl")
	httpUrl = "http://" + httpUrl + "/home/index"
	fmt.Println("访问页面体验:", httpUrl)
	cmd := exec.Command("open", httpUrl)
	_, _ = cmd.Output()
}
