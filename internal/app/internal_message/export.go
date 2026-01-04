package internal_message

import (
	"github.com/gin-gonic/gin"
)

func Router(g *gin.RouterGroup) {
	controller := NewController()
	g.POST("/message/send", controller.SendMessage)
}
