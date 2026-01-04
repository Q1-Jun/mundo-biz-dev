package admin

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/internal/app/customer/Q_A_handler"
	"github.com/yuuki798/TimerMe3/internal/app/es/es_handler"
)

type Entity struct {
}

// Router /api
func (r Entity) Router(g *gin.RouterGroup) {

	// 这一部分开发人员使用
	g.POST("/es/index", es_handler.CreateIndex)
	g.POST("/es/document", es_handler.CreateDocument)
	g.GET("/es/document", es_handler.GetDocument)
	g.PUT("/es/document", es_handler.UpdateDocument)
	g.DELETE("/es/document", es_handler.DeleteDocument)

	g.GET("/feedback/admissionread", Q_A_handler.AdmissionRead)
	g.POST("/feedback/update", Q_A_handler.UpdateFeedback)

	g.POST("/faq/create", Q_A_handler.CreateFAQ)
	g.POST("/faq/update", Q_A_handler.UpdateFAQ)
	g.DELETE("/faq/delete", Q_A_handler.DelectFAQ)

	g.POST("/cert_exam", es_handler.CertExam)
	g.GET("/get_exam", es_handler.GetExam)

	g.GET("/audit", es_handler.GetAuditCounts)

	g.GET("/audit/question/posts", es_handler.GetPendingPost)
	g.POST("/audit/question/posts/:id", es_handler.ApprovePost)

	g.GET("/audit/answer", es_handler.GetPendingAnswers)
	g.POST("/audit/answer/:id", es_handler.ApproveAnswer)

	g.GET("/audit/update/requests", es_handler.GetPendingUpdateRequests)
	g.POST("/audit/update/requests/:id", es_handler.ApproveUpdateRequest)
	g.POST("/offical/:id", es_handler.OfficalRecognition)

}
