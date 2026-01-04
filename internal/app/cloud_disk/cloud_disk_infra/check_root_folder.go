package cloud_disk_infra

import (
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_entity"
)

func checkRootFolderExist(uid uint) bool {
	var rootFolder cloud_disk_entity.Folder
	affected := dbx.DB.Where("uid = ? and path = ?", uid, "/").First(&rootFolder).RowsAffected
	if affected == 0 {
		return false
	}
	return true
}

func createRootFolder(uid uint) (err error) {
	rootFolder := cloud_disk_entity.Folder{
		Name:           "",
		Uid:            uid,
		ParentFolderId: 0,
		//Path:           "/",
	}
	err = dbx.DB.Create(&rootFolder).Error
	return
}
