package team_entity

import (
	"github.com/yuuki798/TimerMe3/core/model"
)

type Team struct {
	model.BaseModel
	Name         string `json:"name"`
	Introduction string `json:"introduction"`
	Contact      string `json:"contact"`

	TotalNumber int    `json:"total_number"` // 预计接受人数
	Number      int    `json:"number"`       // 接受人数
	PublisherId uint   `json:"publisher_id"` // 发布者uid
	Hiring      bool   `json:"hiring"`       // 是否招募中
	Require     string `json:"require"`      // 招募要求
}

// Apply 报名表
type Apply struct {
	model.BaseModel
	//TeamName     string
	//Introduction string
	TeamID uint `json:"team_id"` // 报名的团队ID
	UserId uint `json:"user_id"` // 报名者uid
	//Accepted    string `json:"state"`    // 申请状态
	Accepted bool `json:"accepted"` // 是否接受
	//PublisherId  uint
}

//——————————————————————————

type AllTeam struct {
	Content []ShowAllTeam
}

type ShowAllTeam struct {
	Name         string
	Introduction string
	Require      string
	Number       string
	Publisher    string
	Contact      string
	ID           uint
}

type MyCreate struct {
	Content []ShowMyCreate
}

type ShowMyCreate struct {
	Name         string
	Introduction string
	Require      string
	Number       string
	Publisher    string
	Pending      int64
	Contact      string
	ID           uint
}

type MyJoin struct {
	Content []ShowMyJoin
}

type ShowMyJoin struct {
	Name         string
	Introduction string
	Require      string
	Number       string
	Contact      string
	Publisher    string
	Accepted     bool
	ID           uint
}

type Pending struct {
	Content []ShowPending
}

type ShowPending struct {
	Name         string
	Introduction string
	ID           uint
}
