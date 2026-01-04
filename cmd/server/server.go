package server

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	pb "github.com/trancecho/mundo-proto-sdk/timerme_pb"
	"github.com/yuuki798/TimerMe3/config"
	"github.com/yuuki798/TimerMe3/core/cache"
	"github.com/yuuki798/TimerMe3/core/database"
	"github.com/yuuki798/TimerMe3/core/ginx"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/kernel"
	"github.com/yuuki798/TimerMe3/core/logx"
	"github.com/yuuki798/TimerMe3/internal/app/qa"
	"github.com/yuuki798/TimerMe3/internal/ip"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

var (
	configYml  string
	engine     *kernel.Engine
	grpcServer *grpc.Server
	StartCmd   = &cobra.Command{
		Use:     "server",
		Short:   "Set Application config info",
		Example: "main server -c config/settings.yml",
		PreRun: func(cmd *cobra.Command, args []string) {
			SetUp()
		},
		Run: func(cmd *cobra.Command, args []string) {
			println("Starting Server...")
			Run()
		},
	}
)

var env string

func init() {
	// 解析命令行参数
	mode := flag.String("mode", "dev", "运行模式")
	flag.Parse()

	// 获取命令行参数
	if *mode == "dev" {
		configYml = "config/config.dev.yaml"
	} else if *mode == "prod" {
		configYml = "config/config.prod.yaml"
	} else if *mode == "docker" {
		configYml = "config/config.docker.yaml"
	} else {
		log.Fatalf("无效的运行模式: %s", *mode)
	}

}

func SetUp() {
	println("Loading config...")

	// 初始化全局 ctx
	ctx, cancel := context.WithCancel(context.Background())

	// 初始化资源管理器
	engine = &kernel.Engine{Ctx: ctx, Cancel: cancel}

	// 顺序不能变 logger依赖config logger后面的同时依赖logger和config 否则crash
	config.LoadConfig(configYml)
	if config.GetConfig().MODE == "" || config.GetConfig().MODE == "debug" {
		//logx.Init(zapcore.DebugLevel)
	} else {
		//logx.Init(zapcore.InfoLevel)
	}

	database.InitDB()
	cache.InitCache()
	engine.Gin = ginx.GinInit()
	logx.InitLogger(zap.InfoLevel)
	// 初始化 gRPC 服务
	grpcServer = grpc.NewServer()
	qaService := qa.GrpcService{Db: dbx.DB}
	pb.RegisterQAServiceServer(grpcServer, &qaService)
}

// 运行 Gin 服务器
func Run() {
	// 创建 HTTP 服务器实例
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", config.GetConfig().Host, config.GetConfig().Port),
		Handler: engine.Gin,
	}

	// 启动服务器（异步启动，避免阻塞）
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			color.Red("Server Error: %s", err.Error())
		}
	}()

	// 启动 gRPC 服务器
	go func() {
		lis, err := net.Listen("tcp", viper.GetString("grpc.port")) // gRPC port
		if err != nil {
			log.Fatalf("failed to listen: %v", err)
		}
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	// 打印服务器启动信息
	color.Green("Server running at:")
	color.Green("-  Local:   http://localhost:%s", config.GetConfig().Port)
	for _, host := range ip.GetLocalHost() {
		color.Green("-  Network: http://%s:%s", host, config.GetConfig().Port)
	}
	color.Green("-  gRPC:    localhost:", viper.GetString("grpc.port"))

	// 捕获系统信号，等待关闭信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 捕获 SIGINT 和 SIGTERM 信号
	<-quit
	color.Blue("Shutting down server...")

	// 优雅地关闭 gRPC 服务器
	grpcServer.GracefulStop()

	// 创建一个带超时的上下文用于优雅地关闭服务器
	ctx, cancel := context.WithTimeout(engine.Ctx, 5*time.Second)
	defer cancel()

	// 优雅地关闭服务器
	if err := srv.Shutdown(ctx); err != nil {
		color.Yellow("Server forced to shutdown: %s", err.Error())
	} else {
		color.Green("Server exited gracefully")
	}
}
