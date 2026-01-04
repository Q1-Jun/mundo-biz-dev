package task_entity

import (
	"github.com/robfig/cron/v3"
	"github.com/yuuki798/TimerMe3/core/model"
	"time"
)

type Task struct {
	model.BaseModel
	Uid         uint       `json:"uid" form:"uid"`
	Name        string     `json:"name" form:"name"`
	Duration    int        `json:"duration" form:"duration"`
	IsCompleted bool       `json:"is_completed" form:"is_completed"`
	StartTime   time.Time  `json:"start_time" form:"start_time"`
	EndTime     time.Time  `json:"end_time" form:"end_time"`
	Status      string     `json:"status" form:"status"`
	TotalTime   int        `json:"total_time" form:"total_time"`
	Cron        *cron.Cron `json:"cron" form:"cron" gorm:"-"`
	Type        uint       `json:"type" form:"type"` //1是记时间，2是打卡
	CheckIn     []CheckIn  `json:"check_in" form:"check_in" gorm:"foreignKey:TaskID"`
	CheckStatus string     `json:"check_status" form:"check_status"` //分享状态 public or private
	CronID      cron.EntryID
}

type CheckIn struct {
	model.BaseModel
	Uid       uint      `json:"uid"`
	TaskID    uint      `json:"task_id"`
	CheckInAt time.Time `json:"check_in_at"`
	Status    string    `json:"status"` // "completed" or "missed"
}

func (t *Task) CancelCheckIn() {
	if t.Cron != nil {
		t.Cron.Remove(t.CronID)
		t.Cron.Stop()
	}
}
