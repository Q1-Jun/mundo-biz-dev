package cloud_disk_entity

import "github.com/yuuki798/TimerMe3/core/model"

// 三个实体，一个文件夹，一个文件，一个用户操作日志表

// Folder 如果是根目录，name为空，path为"/"，parent_folder_id为0
type Folder struct {
	model.BaseModel
	Uid            uint   `json:"uid" form:"uid"`
	Name           string `json:"name" form:"name"`
	ParentFolderId uint   `json:"parent_folder_id" form:"parent_folder_id"`
	//Path           string `json:"path" form:"path"`
}

type File struct {
	model.BaseModel        // 一个文件
	Uid             uint   `json:"uid" form:"uid"`
	FolderId        uint   `json:"folder_id" form:"folder_id"`
	Name            string `json:"name" form:"name"`
	MineType        string `json:"mine_type" form:"mine_type"`
	Size            int64  `json:"size" form:"size"`
	Hotness         int64  `json:"hotness" form:"hotness"`
}

type UserOperationLog struct {
	model.BaseModel
	Uid      uint   `json:"uid" form:"uid"`
	OpType   string `json:"op_type" form:"op_type"`
	TargetId uint   `json:"target_id" form:"target_id"`
}
