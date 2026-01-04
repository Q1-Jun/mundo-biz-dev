package invite_code_entity

import "github.com/yuuki798/TimerMe3/core/model"

type InviteCode struct {
	model.BaseModel
	Creater      string
	Uid          uint
	Code         string `gorm:"not null"`
	InvitedCount int    `gorm:"default:0"`
}
