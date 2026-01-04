package checkin_entity

import (
	"time"

	"github.com/yuuki798/TimerMe3/core/model"
)

type Group struct {
	model.BaseModel
	OwnerID     uint   `json:"owner_id" gorm:"column:owner_id;index"`
	Name        string `json:"name" gorm:"column:name;size:100;not null"`
	Description string `json:"description" gorm:"column:description;type:text"`
	Status      uint8  `json:"status" gorm:"column:status;default:1"` //1正常，0关闭
}

type GroupMember struct {
	model.BaseModel
	Role    string `json:"role" gorm:"column:role;size:20"` // admin / member
	UserID  uint   `json:"user_id" gorm:"column:user_id;index;uniqueIndex:uk_group_user"`
	GroupID uint   `json:"groups_id" gorm:"column:groups_id;index;uniqueIndex:uk_group_user"`
	Status  uint8  `json:"status" gorm:"column:status;default:1"`
}

type Task struct {
	model.BaseModel
	GroupID       uint      `json:"group_id" gorm:"column:group_id;index"`
	Title         string    `json:"title" gorm:"column:title;size:100;not null"`
	Status        uint8     `json:"status" gorm:"column:status;default:1"`
	Description   string    `json:"description" gorm:"column:description;type:text"`
	CreatedBy     uint      `json:"created_by" gorm:"column:created_by;index"`
	IsAllowMakeup bool      `json:"is_allow_makeup" gorm:"column:is_allow_makeup;default:true"`
	IsEnablePoint bool      `json:"is_enable_point" gorm:"column:is_enable_point;default:true"`
	StartDate     time.Time `json:"start_date" gorm:"column:start_date;type:date"`
	EndDate       time.Time `json:"end_date" gorm:"column:end_date;type:date"`
	Points        int64     `json:"points" gorm:"column:points;default:0"`
}

// 可要可不要，也可以设计成不能更改任务需求的版本，设计不允许补签，就是不允许
//type TaskRuleVsersion struct {
//	model.BaseModel
//	TaskID           uint `json:"task_id"`
//	MinDuration      int  `json:"min_duration"`
//	MinContentLength int  `json:"min_content_length"`
//	Point            int  `json:"point"`
//}

type Checkin struct {
	model.BaseModel
	TaskID      uint                `json:"task_id" gorm:"column:task_id;index;uniqueIndex:uk_checkin"`
	UserID      uint                `json:"user_id" gorm:"column:user_id;index;uniqueIndex:uk_checkin"`
	GroupID     uint                `json:"group_id" gorm:"column:group_id;index"`
	CheckinDate time.Time           `json:"checkin_date" gorm:"column:checkin_id;type:date;uniqueIndex:uk_checkin"`
	Summary     string              `json:"summary" gorm:"column:summary;type:text"`
	Content     string              `json:"content" gorm:"column:content;type:text"`
	IsMakeup    bool                `json:"is_makeup" gorm:"column:is_makeup;default:false"`
	Status      uint8               `json:"status" gorm:"column:status;default:1"`
	Attachment  []CheckinAttachment `json:"attachment" gorm:"foreignKey:CheckinID"`
}

type CheckinAttachment struct {
	model.BaseModel
	CheckinID uint   `json:"checkin_id" gorm:"column:checkin_id;index"`
	FileType  string `json:"file_type" gorm:"column:file_type;size:20"`
	FileUrl   string `json:"file_url" gorm:"column:file_url;size:255;not null"`
}

type PointAccount struct {
	model.BaseModel
	UserID     uint  `json:"user_id"`
	TotalPoint int64 `json:"point"`
}

//是否有必要吗，checkin表里不是已经设置了，上是否是补签记录了吗
//type MakeupRecord struct {
//	model.BaseModel
//
//}

// 每日统计表，其实还可以有个管理员后台看到未打卡的人的统计表，就是大概这种统计表
type CheckinStatDaily struct {
	model.BaseModel
	GroupID        uint      `json:"group_id" gorm:"column:group_id;index;uniqueIndex:uk_task_date"`
	TaskID         uint      `json:"task_id" gorm:"column:task_id;index;uniqueIndex:uk_task_date"`
	StatDate       time.Time `json:"stat_date" gorm:"column:stat_date;type:date;uniqueIndex:uk_task_date"`
	CompletionRate float64   `json:"completion_rate" gorm:"column:completion_rate"`
	ShouldComplete int       `json:"should_complete" gorm:"column:should_complete"`
	ActualComplete int       `json:"actual_complete" gorm:"column:actual_complete"`
}

//成员统计表

type CheckinStatUser struct {
	model.BaseModel
	GroupID       uint `json:"group_id"`
	TaskID        uint `json:"task_id"`
	UserID        uint `json:"user_id"`
	TotalCheckins int  `json:"total_checkins"`
	ContinualDays int  `json:"continual_days"`
	MakeupTimes   int  `json:"makeup_times"`
}

type AuditLogs struct {
	model.BaseModel
	
}
