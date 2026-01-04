package message_handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/message/message_dto"
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/message/message_entity"
)

// SendMessage 发送消息
func SendMessage(c *gin.Context) {
	var req message_dto.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	msg := message_entity.Message{
		SenderID:   libx.Uid(c),
		ReceiverID: req.ReceiverID,
		Content:    req.Content,
		Timestamp:  time.Now(),
		Status:     "sent",
	}

	if err := dbx.DB.Create(&msg).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "发送消息失败", err)
		return
	}

	libx.Ok(c, "消息发送成功", message_dto.NewMessageResponse(&msg))
}

// GetChatHistory 获取聊天记录
func GetChatHistory(c *gin.Context) {
	friendID := c.Param("friend_id")
	userID := libx.Uid(c)

	var messages []message_entity.Message
	if err := dbx.DB.Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)",
		userID, friendID, friendID, userID).
		Order("timestamp asc").Find(&messages).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取聊天记录失败", err)
		return
	}

	libx.Ok(c, "获取成功", message_dto.NewChatHistoryResponse(messages))
}

// MarkMessageAsRead 标记消息为已读
func MarkMessageAsRead(c *gin.Context) {
	var req message_dto.MarkMessageRequest
	if err := c.ShouldBindUri(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	if err := dbx.DB.Model(&message_entity.Message{}).
		Where("id = ?", req.MessageID).
		Update("status", "read").Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "更新消息状态失败", err)
		return
	}

	libx.Ok(c, "消息状态已更新", nil)
}
