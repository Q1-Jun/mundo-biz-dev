package user_entity

import (
	"github.com/yuuki798/TimerMe3/core/model"
	"time"
)

type BaseUser struct {
	//gorm.Model
	model.BaseModel
	Username       string    `json:"username" `
	PasswordHash   string    `json:"-"` // 存储加密后的密码,不进行传输
	Email          string    `json:"email" `
	Phone          string    `json:"phone,omitempty"`
	Role           string    `json:"role"` //admin 和 user
	DateOfBirth    time.Time `json:"date_of_birth,omitempty" gorm:"default:1970-01-01"`
	ProfilePicture string    `json:"profile_picture,omitempty"` // 用户头像
	LastLogin      time.Time `json:"last_login,omitempty"`
	Valid          bool      `json:"valid,omitempty"` // 用户是否有效
	Gender         string    `json:"gender,omitempty"`
	Bio            string    `json:"bio,omitempty"`
	Tags           string    `json:"tags,omitempty"`
}

// 定义用户的结构
type MundoUser struct {
	BaseUser
	School      string `json:"school,omitempty"`
	StudentId   string `json:"student_id,omitempty"`
	StudentName string `json:"student_name,omitempty"`
	StuffType   string `json:"stuff_type,omitempty"`
	StuffState  string `json:"stuff_state,omitempty"`
	UnitCode    string `json:"unit_code,omitempty"`
	Grade       string `json:"grade,omitempty"`

	WechatOpenId string `json:"wechat_open_id,omitempty"`
	WechatName   string `json:"wechat_name,omitempty"`
}
