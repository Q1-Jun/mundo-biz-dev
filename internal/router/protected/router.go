package protected

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/middleware/web"
	"github.com/yuuki798/TimerMe3/internal/app/anonymity/anonymity_handler"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_handler"
	"github.com/yuuki798/TimerMe3/internal/app/customer/Q_A_handler"
	"github.com/yuuki798/TimerMe3/internal/app/download/download_handler"
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/friend/friend_handler"
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/group/group_handler"
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/message/message_handler"
	"github.com/yuuki798/TimerMe3/internal/app/getfiles/getfiles_handler"
	"github.com/yuuki798/TimerMe3/internal/app/information/information_handler"
	"github.com/yuuki798/TimerMe3/internal/app/internal_message"
	"github.com/yuuki798/TimerMe3/internal/app/invite_code/invite_code_handler"
	"github.com/yuuki798/TimerMe3/internal/app/oss/oss_handler"
	"github.com/yuuki798/TimerMe3/internal/app/ping"
	"github.com/yuuki798/TimerMe3/internal/app/qa/qa_handler"
	"github.com/yuuki798/TimerMe3/internal/app/sealos/sealos_handler"
	"github.com/yuuki798/TimerMe3/internal/app/task/task_handler"
	"github.com/yuuki798/TimerMe3/internal/app/team/team_handler"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_handler"
)

type Entity struct {
}

// Router /api
func (r Entity) Router(g *gin.RouterGroup) {
	g.GET("/ping", ping.Handler)
	g.GET("/profile", user_handler.GetProfile)

	g.GET("/tasks", task_handler.GetTasks)
	g.POST("/tasks", task_handler.CreateTask)
	g.PUT("/tasks/public", task_handler.ChangeTaskStatus)
	g.GET("/tasks/public", task_handler.GetPublicTasks)
	g.GET("/tasks/checkins", task_handler.GetCheckIns)
	g.PUT("/tasks/:id", task_handler.UpdateTask)
	g.DELETE("/tasks/:id", task_handler.DeleteTask)

	g.PUT("/tasks/:id/start", task_handler.StartTask)
	g.PUT("/tasks/:id/pause", task_handler.PauseTask)
	g.PUT("/tasks/:id/complete", task_handler.CompleteTask)
	g.PUT("/tasks/:id/reset", task_handler.ResetTask)
	g.POST("/tasks/:id/checkin", task_handler.CheckIn)

	g.POST("/cloud_disk/folder", cloud_disk_handler.AddFolder)
	g.GET("/cloud_disk/folder", cloud_disk_handler.GetSonFolders)
	g.PUT("/cloud_disk/folder", cloud_disk_handler.UpdateFolder)
	g.DELETE("/cloud_disk/folder", cloud_disk_handler.DeleteFolder)

	g.POST("/cloud_disk/file", cloud_disk_handler.AddFile)
	g.GET("/cloud_disk/file", cloud_disk_handler.GetFilesFromFolder)
	g.PUT("/cloud_disk/file", cloud_disk_handler.UpdateFile)
	g.DELETE("/cloud_disk/file", cloud_disk_handler.DeleteFile)

	g.POST("/cloud_disk/download", download_handler.DownloadFiles)
	//g.POST("/minio/callback", downloadstatus.HandleMinioCallback)

	g.POST("/cloud_disk/search", cloud_disk_handler.SearchFile)
	g.POST("/cloud_disk/search_folder", cloud_disk_handler.SearchFolder)

	g.GET("/recruitment/campus", information_handler.GetCampus)
	g.GET("/recruitment/companys", information_handler.GetCompany)
	g.GET("/recruitment/jinfos", information_handler.GetJinfo)
	g.GET("/recruitment/jobs", information_handler.GetJob)
	g.GET("/recruitment/jobfairs", information_handler.GetJobfair)
	g.GET("/recruitment/teachins", information_handler.GetTeachin)
	g.GET("/recruitment/students", information_handler.GetStudent)
	g.GET("/recruitment/sinfos", information_handler.GetSinfo)
	g.GET("/recruitment/news", information_handler.GetNews)
	g.GET("/recruitment/lectures", information_handler.GetLecture)
	g.GET("/recruitment/largefairs", information_handler.GetLargefair)
	//聊天相关路由(废弃)
	//g.GET("/ws", websocket.WsHandler)
	//g.DELETE("/ws/delete", websocket.MessageDelete)
	//// 这一部分开发人员使用s
	//g.POST("/es/index", es_handler.CreateIndex)
	//g.POST("/es/document", es_handler.CreateDocument)
	//g.GET("/es/document", es_handler.GetDocument)
	//g.PUT("/es/document", es_handler.UpdateDocument)
	//g.DELETE("/es/document", es_handler.DeleteDocument)
	g.GET("/feedback/userread", Q_A_handler.UserRead)
	g.POST("/feedback/send", Q_A_handler.CreatFeedback)
	g.DELETE("/feedback/delete", Q_A_handler.DeleteFeedback)
	g.POST("/question/posts", qa_handler.CreateQuestionPost)
	g.PUT("/question/posts/:id", qa_handler.UpdateQuestionPost)
	g.GET("/question/posts/:id", web.IncreaseViewCount(), qa_handler.GetQuestionWithAnswers)
	g.DELETE("/question/posts/:id", qa_handler.DelQuestionPost)
	g.POST("/question/posts/:id", qa_handler.RestoreQuestionPost)
	// 答案相关路由
	g.POST("/question/posts/:id/answers", qa_handler.CreateAnswer)
	g.DELETE("/question/posts/:id/answers/:answerid", qa_handler.DelAnswer)
	// 点赞/撤回点赞路由
	g.POST("/question/posts/:id/answers/:answerid/like", qa_handler.ToggleLike)
	g.POST("/question/posts/:id/like", qa_handler.TogglePostLike)
	g.GET("/question/posts/:id/answers/like", qa_handler.GetLikesStatusForAnswers)
	// 搜索帖子路由
	g.POST("/question/posts/search", qa_handler.SearchQuestion)
	g.GET("/question/posts/:id/picture", qa_handler.GetQuestionPostPictures)
	g.GET("/question/posts/:id/answers/:answerid/picture", qa_handler.GetAnswerPictures)
	g.GET("/question/posted", qa_handler.GetQuestionUserPosted)
	// 标签相关路由
	g.POST("/tags", qa_handler.CreateTag)
	g.DELETE("/tags/:id", qa_handler.DeleteTag)
	g.PUT("/tags/:id", qa_handler.UpdateTag)

	// 好友相关的路由
	g.POST("/friends/add", friend_handler.AddFriend)               // 发送好友请求
	g.POST("/friends/handler", friend_handler.HandleFriendRequest) // 接受好友请求
	g.POST("/friends/delete", friend_handler.DeleteFriend)         // 删除好友
	g.GET("/friends", friend_handler.GetFriends)                   // 获取好友列表

	// 群组相关的路由
	g.POST("/groups/create", group_handler.CreateGroup)       // 创建群聊
	g.POST("/groups/invite", group_handler.InviteToGroup)     // 邀请成员
	g.DELETE("/groups/remove", group_handler.RemoveFromGroup) // 移除群成员
	g.POST("/groups/setadmin", group_handler.SetAdmin)        // 设置管理员
	g.DELETE("/groups/disband", group_handler.DisbandGroup)   // 解散群聊
	//g.PUT("/groups/updateannouncement", group_handler.UpdateGroupAnnouncement) // 更新群公告
	g.GET("/groups/:id", group_handler.GetGroupInfo) // 获取群聊信息
	g.POST("/groups/join", group_handler.JoinGroup)
	//g.GET("/groups/search", group_handler.SearchGroup) // 通过群号搜索群聊

	//好友发信息页面路由ggit push origin feature/revise-secret
	g.POST("/chat/send", message_handler.SendMessage)
	g.GET("/chat/history/:friend_id", message_handler.GetChatHistory)
	g.PUT("/chat/read/:message_id", message_handler.MarkMessageAsRead)

	g.POST("/invite", invite_code_handler.Getinvitecode)
	g.PUT("/invite/increase", invite_code_handler.Increaseinvitecode)
	g.GET("/invite/codes", invite_code_handler.GetAllinvitecode)
	g.DELETE("/invite/code", invite_code_handler.DeleteInviteCode)

	g.POST("/myteam", team_handler.TeamCreate)
	g.PUT("/myteam", team_handler.TeamUpdate)
	g.DELETE("/myteam", team_handler.TeamDelete)
	g.POST("/myteam/examine", team_handler.AcceptApply)
	g.DELETE("/myteam/delete", team_handler.DeleteApply)
	g.GET("/myteam", team_handler.ReadMyTeam)
	g.POST("/allteam", team_handler.CreateApply)
	g.POST("/myteam/allexamine", team_handler.ReadPending)
	g.GET("/myteam/search", team_handler.TeamSearch)

	g.POST("/anonymity", anonymity_handler.AddFileAnonymously)

	g.POST("/oss/upload", oss_handler.OssPut)
	g.GET("/oss/download", oss_handler.OssGet)
	g.DELETE("/oss/delete", oss_handler.OssDelete)
	g.GET("/oss/get", oss_handler.GetFilesFromFolder)
	g.POST("/oss/folder", oss_handler.AddFolder)
	g.DELETE("/oss/folder", oss_handler.DeleteFolder)
	g.GET("/oss/folder", oss_handler.GetSonFolders)
	//积分签到(移步gateway)
	//g.GET("/sign", points_handler.Sign)

	g.POST("/sealos/folder", sealos_handler.CreateFolderHandler)
	g.PUT("/sealos/folder", sealos_handler.UpdateFolderNameHandler)
	g.DELETE("/sealos/folder", sealos_handler.DeleteFolderHandler)
	g.GET("/sealos/folder", sealos_handler.GetSonFoldersHandler)

	g.POST("/sealos/file", sealos_handler.AddFile)
	g.GET("/sealos/file", sealos_handler.GetFilesFromFolder)
	g.PUT("/sealos/file", sealos_handler.UpdateFileName)
	g.DELETE("/sealos/file", sealos_handler.DeleteFile)

	g.POST("/files", getfiles_handler.GetFiles)
	g.POST("/sealos/generate-url", sealos_handler.GenerateDownloadURL)
	g.POST("/sealos/preview", sealos_handler.GeneratePreviewURL)

	internal_message.Router(g)
	//customer_chat.CustomerServiceRouter(g)
}
