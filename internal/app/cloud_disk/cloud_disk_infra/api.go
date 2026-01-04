package cloud_disk_infra

import (
	"log"
	"strconv"
)

func CheckRootFolderAndCreate(uid uint) (err error) {
	exist := checkRootFolderExist(uid)
	if !exist {
		err = createRootFolder(uid)
		log.Println("用户id：" + strconv.Itoa(int(uid)) + "的根文件夹不存在，已创建")
	}
	return
}
