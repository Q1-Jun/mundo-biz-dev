package checkin_dto

import (
	"time"

	"github.com/yuuki798/TimerMe3/internal/app/checkin/checkin_entity"
)

type CreateGroupReq struct {
	GroupName string `json:"group_name"`
}

type InviteGroupMemberReq struct {
	UserId  uint `json:"user_id"`
	GroupId uint `json:"group_id"`
}
type UpdateGroupMemberRole struct{}

type QuitGroupReq struct {
	GroupId 	uint 			`json:"group_id"`
}

type TransferAdminRoleReq struct {
	GroupId     uint 		`json:"group_id"`
	NewAdminId  uint 		`json:"new_admin_id"`
}
type AddTaskReq struct {
	GroupId     uint      `json:"group_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	AllowMakeup bool      `json:"allow_makeup"`
	EnablePoint bool      `json:"enable_point"`
}

type UpdateTaskReq struct{
	TaskId      uint      `json:"task_id"`
	GroupId     uint      `json:"group_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	AllowMakeup bool      `json:"allow_makeup"`
	EnablePoint bool      `json:"enable_point"`
	Updatetime  time.Time `json:"update_time"`
}

type DeleteTaskReq struct{
	TaskId  	uint 	 `json:"task_id"`
	GroupId 	uint 	 `json:"group_id"`
	Delete_Time time.Time `json:"delete_time"`
}

type AddCheckin struct {
	TaskID      uint                               `json:"task_id"`
	Summary     string                             `json:"summary"`
	Content     string                             `json:"content"`
	Attachments []checkin_entity.CheckinAttachment `json:"attachments"`
}

type AddMakeupReq struct {
	TaskID      uint                               `json:"task_id"`
	Summary     string                             `json:"summary"`
	Content     string                             `json:"content"`
	Attachments []checkin_entity.CheckinAttachment `json:"attachments"`
	Date        time.Time                          `json:"date"`
}

