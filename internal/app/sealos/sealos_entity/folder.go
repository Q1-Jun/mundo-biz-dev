package sealos_entity

import "github.com/yuuki798/TimerMe3/core/model"

// Folder 如果是根目录，name为空，path为"/"，parent_folder_id为0
type Folder struct {
	model.BaseModel
	Uid            uint   `json:"uid" form:"uid"`
	Name           string `json:"name" form:"name"`
	ParentFolderId uint   `json:"parent_folder_id" form:"parent_folder_id"`
	//Path           string `json:"path" form:"path"`
}
