package cloud_disk_infra

import (
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_entity"
)

func GetPathWithId(id uint) string {
	//使用递归的方式获取文件夹的路径
	var folder cloud_disk_entity.Folder
	dbx.DB.Where("id = ?", id).First(&folder)
	if folder.ID == 0 {
		return ""
	}
	if folder.ParentFolderId == 0 {
		return "/" + folder.Name
	} else {
		return GetPathWithId(folder.ParentFolderId) + "/" + folder.Name
	}
}
