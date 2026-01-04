package sealos_entity

import "github.com/yuuki798/TimerMe3/core/model"

type File struct {
	model.BaseModel        // 一个文件
	Uid             uint   `json:"uid" form:"uid"`
	FolderId        uint   `json:"folder_id" form:"folder_id"`
	Name            string `json:"name" form:"name"`
	MineType        string `json:"mine_type" form:"mine_type"`
	Size            int64  `json:"size" form:"size"`
	Hotness         int64  `json:"hotness" form:"hotness"`
}
