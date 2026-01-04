package oss_entity

import (
	"github.com/yuuki798/TimerMe3/core/model"
)

type QiNiuFile struct {
	model.BaseModel
	Username string
	Uid      uint
	Folder   string
	Filename string
	FileKey  string
	FileHash string
}
