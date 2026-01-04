package dbx

import (
	"github.com/yuuki798/TimerMe3/internal/app/anonymity/anonymity_entity"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_entity"
	"github.com/yuuki798/TimerMe3/internal/app/customer/Q_A_entity"
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/friend/friend_entity"
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/group/group_entity"
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/message/message_entity"
	"github.com/yuuki798/TimerMe3/internal/app/team/team_entity"
	"github.com/yuuki798/TimerMe3/internal/model"
	"github.com/yuuki798/TimerMe3/internal/app/checkin/checkin_entity"
	"github.com/yuuki798/TimerMe3/internal/app/invite_code/invite_code_entity"

	"github.com/yuuki798/TimerMe3/internal/app/es/es_dto"

	"github.com/yuuki798/TimerMe3/internal/app/task/task_entity"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_entity"
	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		//&ping.TestModel{},
		&user_entity.MundoUser{},
		//&user_entity.EmailVerification{},
		&task_entity.Task{},
		&task_entity.CheckIn{},
		&cloud_disk_entity.File{},
		&cloud_disk_entity.Folder{},
		&cloud_disk_entity.UserOperationLog{},
		&Q_A_entity.FAQ{},
		&Q_A_entity.Feedback{},
		&model.Tag{},
		&model.QuestionPost{},
		&model.Answer{},
		&model.Like{},
		&model.ViewRecord{},

		&friend_entity.Friend{},
		&friend_entity.FriendRequest{},
		&group_entity.Group{},
		&group_entity.GroupMember{},
		&message_entity.Message{},

		&invite_code_entity.InviteCode{},

		&model.RejectionRecord{},
		&es_dto.CertExamReq{},
		&model.QuestionPostUpdateRequest{},
		&model.RejectionRecord{},
		&model.PostLike{},

		&team_entity.Team{},
		&team_entity.Apply{},

		&anonymity_entity.Anonymity{},
	)
	return err
}
