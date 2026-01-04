package getfiles_entity

import "github.com/yuuki798/TimerMe3/core/model"

type Folder struct {
	model.BaseModel
	ID             uint   `gorm:"primaryKey"`
	Uid            uint   `json:"uid" form:"uid"`
	Name           string `json:"name" form:"name"`
	ParentFolderId uint   `json:"parent_folder_id" form:"parent_folder_id"`
	//Path           string `json:"path" form:"path"`
}

type File struct {
	model.BaseModel        // 一个文件
	FolderId        uint   `json:"folder_id" form:"folder_id"`
	Name            string `json:"name" form:"name"`
	Size            int64  `json:"size" form:"size"`
	Hotness         int64  `json:"hotness" form:"hotness"`
	UpdatedAt       string `json:"updated_at" form:"updated_at"`
}
