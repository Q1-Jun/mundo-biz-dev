package router

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/internal/app/customer/Q_A_handler"
	"github.com/yuuki798/TimerMe3/internal/app/ping"
	"github.com/yuuki798/TimerMe3/internal/app/qa/qa_handler"
	"github.com/yuuki798/TimerMe3/internal/app/team/team_handler"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_handler"
)

type Entity struct {
}

func (r Entity) Router(g *gin.RouterGroup) {
	g.GET("/ping", ping.Handler)
	//g.POST("/api/register", user_handler.EmailRegister)
	//g.POST("/api/register/v2", user_handler.EmailRegisterV2)
	// 邮箱验证接口
	//g.GET("/api/verify", user_handler.VerifyEmail)
	//g.POST("/api/verify/v2", user_handler.VerifyEmailV2)
	// 登录接口
	g.POST("/api/login", user_handler.Login)

	// HduHelpLoginCallback
	//g.POST("/api/user/third/hduhelp/callback", user_handler.HduHelpLoginCallback)
	//g.GET("/mysql", ping.TestMysql)
	//g.GET("/redis", ping.TestRedis)
	g.GET("/api/allteam", team_handler.ReadAllTeam)
	g.GET("/api/faq/read", Q_A_handler.ReadFAQ)
	// Home页面路由
	g.GET("/api/question/post", qa_handler.GetRecentAndHotPosts)
	g.POST("/api/item", qa_handler.GetQuestionList)
	g.GET("/api/tags", qa_handler.GetTags)
}
