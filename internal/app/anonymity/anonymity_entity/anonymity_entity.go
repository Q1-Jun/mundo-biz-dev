package anonymity_entity

import "github.com/yuuki798/TimerMe3/core/model"

type Anonymity struct {
	model.BaseModel
	Name     string `json:"name"` // 文件名
	Size     int64  `json:"size"` // 文件大小
	MineType string `json:"mine_type" form:"mine_type"`
	URL      string `json:"url" form:"url"`
}
