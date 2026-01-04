package message_entity

import (
	"github.com/yuuki798/TimerMe3/core/model"
	"time"
)

// Message 代表聊天消息表
type Message struct {
	model.BaseModel
	SenderID   uint      `json:"sender_id" gorm:"not null;index"`               // 发送者ID
	ReceiverID uint      `json:"receiver_id" gorm:"not null;index"`             // 接收者ID
	Content    string    `json:"content" gorm:"type:text;not null"`             // 消息内容
	Timestamp  time.Time `json:"timestamp" gorm:"autoCreateTime"`               // 发送时间
	Status     string    `json:"status" gorm:"type:varchar(10);default:'sent'"` // 消息状态（sent, read）
}

// TableName 指定表名
func (Message) TableName() string {
	return "messages"
}
