package router

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/builder"
	"github.com/yuuki798/TimerMe3/core/middleware/response"
	"github.com/yuuki798/TimerMe3/core/middleware/web"
	"github.com/yuuki798/TimerMe3/internal/router/protected"
	"github.com/yuuki798/TimerMe3/internal/router/protected/admin"
)

func GenerateRouters(r *gin.Engine) *gin.Engine {

	newGroup := &builder.MyGroup{
		G: r.Group("/"),
	}

	baseGroup := builder.NewGroupBuilder().
		SetName("base").
		AddRoute("").
		SetFatherGroup(newGroup).
		AddMiddleware(response.ResponseMiddleware()).
		SetRoutes(Entity{}.Router).
		Build()

	builder.GetMyGroupDetail(baseGroup)
	{
		// 继承/base
		protectedGroup := builder.NewGroupBuilder().
			SetName("protected").
			SetFatherGroup(baseGroup).
			AddRoute("/api").
			AddMiddleware(web.JWTAuthMiddleware()). // 使用 JWTAuthMiddleware 中间件
			SetRoutes(protected.Entity{}.Router).
			Build()

		//adminGroup := builder.NewGroupBuilder().
		//	SetName("admin").
		//	SetFatherGroup(protectedGroup).
		//	//AddMiddleware(web.AdminAuthMiddleware()). // 使用 AdminAuthMiddleware 中间件
		//	SetRoutes(protected.Entity{}.Router).
		//	Build()
		{
			adminGroup := builder.NewGroupBuilder().
				SetName("admin").
				SetFatherGroup(protectedGroup).
				AddMiddleware(web.AdminMiddleware()). // 使用 AdminAuthMiddleware 中间件
				SetRoutes(admin.Entity{}.Router).
				Build()

			builder.GetMyGroupDetail(adminGroup)
		}

		builder.GetMyGroupDetail(protectedGroup)
		//builder.GetMyGroupDetail(adminGroup)
	}
	return r
}
