package group_entity

import (
	"github.com/yuuki798/TimerMe3/core/model"
	"time"
)

// Group 代表群组表
type Group struct {
	model.BaseModel
	Name              string `json:"name" form:"name"`
	OwnerID           uint   `json:"owner_id" form:"owner_id"` // 群主 ID
	Announcement      string `json:"announcement" form:"announcement"`
	IsCustomerService bool   `json:"is_customer_service" form:"is_customer_service"` // 是否为客服群组
	CustomerId        uint   `json:"customer_id" form:"customer_id"`                 // 如果is_customer_service为true，则表示客服ID
}

// GroupMember 代表群成员表
type GroupMember struct {
	model.BaseModel
	GroupID  uint      `json:"group_id" form:"group_id"`
	UserID   uint      `json:"user_id" form:"user_id"`
	Role     string    `json:"role" form:"role"` // 角色（member, admin, owner）
	JoinedAt time.Time `json:"joined_at" form:"joined_at"`
}

const (
	MemberRole = "member" // 普通成员
	AdminRole  = "admin"  // 管理员
	OwnerRole  = "owner"  // 群主
)

// GroupInvitation 表示群组邀请
type GroupInvitation struct {
	model.BaseModel
	GroupID    uint `gorm:"not null;index" json:"group_id"`    // 群 ID
	SenderID   uint `gorm:"not null;index" json:"sender_id"`   // 发送邀请的人
	ReceiverID uint `gorm:"not null;index" json:"receiver_id"` // 被邀请的人
	Status     int  `gorm:"not null;default:0" json:"status"`  // 0: 待处理, 1: 已接受, 2: 已拒绝
}
