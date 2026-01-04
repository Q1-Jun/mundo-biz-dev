package Q_A_entity

import "github.com/yuuki798/TimerMe3/core/model"

// 常见问题
type FAQ struct {
	model.BaseModel
	Uid      uint //常见问题的提出者
	Question string
	Answer   string
}

// 反馈
type Feedback struct {
	model.BaseModel
	Uid          uint //问题提出者
	Question     string
	Answer       string
	RespondentId uint //问题回答者
}
