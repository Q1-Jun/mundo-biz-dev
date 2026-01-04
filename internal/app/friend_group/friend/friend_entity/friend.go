package friend_entity

import (
	"github.com/yuuki798/TimerMe3/core/model"
)

// Friend 代表好友关系表
type Friend struct {
	model.BaseModel
	Username string `json:"username"`  //当前用户名
	UserID   uint   `json:"user_id"`   // 当前用户ID
	FriendID uint   `json:"friend_id"` // 好友的用户ID
	Status   int    `json:"status"`    // 好友状态（1,ending,2, accepted, 3,blocked）
}

// FriendRequest 表示好友请求
type FriendRequest struct {
	model.BaseModel
	SenderID   uint `gorm:"not null;index"`     // 发送者
	ReceiverID uint `gorm:"not null;index"`     // 接收者
	Status     int  `gorm:"not null;default:0"` // 0: 待处理, 1: 已同意, 2: 已拒绝, 3: 已取消
}
