package message_dto

import (
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/message/message_entity"
	"time"
)

/***************** 请求相关DTO *****************/

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	ReceiverID uint   `json:"receiver_id"`
	Content    string `json:"content"`
}

// MarkMessageRequest 标记消息请求（路径参数）
type MarkMessageRequest struct {
	MessageID string `uri:"message_id"`
}

/***************** 响应相关DTO *****************/

// MessageResponse 基础消息响应
type MessageResponse struct {
	ID         uint      `json:"id"`
	SenderID   uint      `json:"sender_id"`
	ReceiverID uint      `json:"receiver_id"`
	Content    string    `json:"content"`
	Timestamp  time.Time `json:"timestamp"`
	Status     string    `json:"status"`
}

// ChatHistoryResponse 聊天历史响应
type ChatHistoryResponse struct {
	Messages []*MessageResponse `json:"messages"`
}

// NewMessageResponse 从实体创建响应
func NewMessageResponse(msg *message_entity.Message) *MessageResponse {
	return &MessageResponse{
		ID:         msg.ID,
		SenderID:   msg.SenderID,
		ReceiverID: msg.ReceiverID,
		Content:    msg.Content,
		Timestamp:  msg.Timestamp,
		Status:     msg.Status,
	}
}

// NewChatHistoryResponse 从实体列表创建响应
func NewChatHistoryResponse(messages []message_entity.Message) *ChatHistoryResponse {
	resp := &ChatHistoryResponse{
		Messages: make([]*MessageResponse, 0, len(messages)),
	}
	for _, msg := range messages {
		resp.Messages = append(resp.Messages, NewMessageResponse(&msg))
	}
	return resp
}
