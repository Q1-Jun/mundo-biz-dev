package cloud_disk_handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/core/miniox"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_dto"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_entity"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_infra"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"
)

// 注意，根目录现在不需要斜杠表示
// minio的目录也是不需要斜杠表示

func AddFile(c *gin.Context) {

	// 1. 获取参数
	var err error
	var req cloud_disk_dto.AddFileReq
	if err = c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}
	// 获取文件
	fileHeader, err := c.FormFile("file")
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "文件错误", err)
		return
	}

	// 2. 参数校验
	if req.Name == "" {
		libx.Err(c, http.StatusBadRequest, "文件名不能为空", nil)
		return
	}
	var file multipart.File

	file, err = fileHeader.Open()
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "无法打开文件", err)
		return
	}
	defer file.Close()

	// 3. 业务逻辑
	uid := libx.Uid(c)
	var newFile cloud_disk_entity.File

	affected := dbx.DB.Where("uid = ? and folder_id = ? and name = ?", uid, req.FolderId, req.Name).First(&newFile).RowsAffected
	if affected > 0 {
		libx.Err(c, http.StatusBadRequest, "该文件夹已存在，请勿重复创建", nil)
		return
	}

	// 获取文件大小
	newFile.Size = fileHeader.Size

	// 获取文件类型
	newFile.MineType = fileHeader.Header.Get("Content-Type")

	newFile.Name = req.Name
	newFile.Uid = uid

	newFile.FolderId = req.FolderId

	// 开始数据库事务
	tx := dbx.DB.Begin()

	err = tx.Create(&newFile).Error
	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "数据库操作失败", err)
		return
	}
	var uuid string
	uuid = strconv.Itoa(int(uid))
	log.Println(uuid + cloud_disk_infra.GetPathWithId(newFile.FolderId) + "/" + newFile.Name + "/")
	// 第二步: 调用Minio创建文件夹
	//err = miniox.AddFolder("timerme", uuid+cloud_disk_infra.GetPathWithId(newFile.ParentFolderId)+"/"+newFile.Name+"/")
	err = miniox.AddFile("timerme", uuid+cloud_disk_infra.GetPathWithId(newFile.FolderId)+"/"+newFile.Name, file, fileHeader.Size, newFile.MineType)
	if err != nil {
		tx.Rollback() // 回滚数据库事务, 保持一致性
		libx.Err(c, http.StatusInternalServerError, "创建文件夹失败", err)
		return
	}

	// 提交事务
	if err = tx.Commit().Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "提交事务失败", err)
		return
	}

	libx.Ok(c, "文件创建成功")
}

func GetFilesFromFolder(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req cloud_disk_dto.GetSonFoldersReq

	if err = c.ShouldBindQuery(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	//// 2. 参数校验
	//if req.Id == -1 {
	//	libx.Err(c, http.StatusBadRequest, "父文件夹id不能为空", nil)
	//	return
	//}

	// 3. 业务逻辑
	uid := libx.Uid(c)
	var files []cloud_disk_entity.File
	var folders []cloud_disk_entity.Folder

	if req.Id != 0 {
		affected := dbx.DB.Where("id = ? and uid=?", req.Id, uid).Find(&folders).RowsAffected
		if affected == 0 {
			libx.Err(c, http.StatusBadRequest, "文件夹不存在", nil)
			return
		}
	}

	affected := dbx.DB.Where("folder_id = ? and uid=?", req.Id, uid).Find(&files).RowsAffected
	if affected == 0 {
		//	libx.Err(c, http.StatusBadRequest, "找不到文件", nil)
		//	return
	}

	var parentFolderId uint
	if len(folders) > 0 {
		parentFolderId = folders[0].ParentFolderId
	}

	libx.Ok(c, "获取文件成功", gin.H{
		"files":             files,
		"current_folder_id": req.Id,
		"parent_folder_id":  parentFolderId,
	})
}

func UpdateFile(c *gin.Context) {
	// 要同时更新数据库和  minio

	// 1. 获取参数
	var err error
	var req cloud_disk_dto.UpdateFileReq
	if err = c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.Name == "" {
		libx.Err(c, http.StatusBadRequest, "文件夹名不能为空", nil)
		return
	}

	// 3. 业务逻辑
	uid := libx.Uid(c)
	var file cloud_disk_entity.File

	affected := dbx.DB.Where("id = ? and uid=?", req.Id, uid).First(&file).RowsAffected
	if affected == 0 {
		libx.Err(c, http.StatusBadRequest, "文件不存在", nil)
		return
	}

	// 新的参数校验，因为minio不允许文件夹名不变的copy策略。
	if file.Name == req.Name {
		libx.Err(c, http.StatusBadRequest, "文件夹名未改变", nil)
	}

	// 开始数据库事务，oss和db的一致性。
	tx := dbx.DB.Begin()
	var uuid string
	uuid = strconv.Itoa(int(uid))

	parentPath := uuid + cloud_disk_infra.GetPathWithId(file.FolderId) + "/"
	folderPath := parentPath + file.Name
	oldPath := folderPath
	newPath := parentPath + req.Name

	//log.Println(oldPath)
	//log.Println(newPath)

	// 更新数据库
	err = tx.Model(&file).Updates(map[string]interface{}{
		"name": req.Name,
	}).Error
	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "数据库操作失败", err)
		return
	}

	//更新minio
	err = miniox.RenameFolder("timerme", oldPath, newPath)
	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "minio操作失败", err)
		return
	}

	// 提交事务
	if err = tx.Commit().Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "提交事务失败", err)
		return
	}

	libx.Ok(c, "文件更新成功", nil)
}

func DeleteFile(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req cloud_disk_dto.DeleteFileReq
	if err = c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.Id == 0 {
		libx.Err(c, http.StatusBadRequest, "文件id不能为空", nil)
		return
	}

	// 3. 业务逻辑
	uid := libx.Uid(c)
	var filex cloud_disk_entity.File
	//var files []cloud_disk_entity.File

	affected := dbx.DB.Where("id = ? and uid=?", req.Id, uid).First(&filex).RowsAffected
	if affected == 0 {
		libx.Err(c, http.StatusBadRequest, "文件夹不存在", nil)
		return
	}

	// 开始数据库事务
	tx := dbx.DB.Begin()

	// 删除文件
	err = tx.Delete(&filex).Error
	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "数据库操作失败", err)
		return
	}

	var uuid string
	uuid = strconv.Itoa(int(uid))

	// 删除minio文件夹
	err = miniox.RemoveFolder("timerme", uuid+cloud_disk_infra.GetPathWithId(filex.FolderId)+"/"+filex.Name)
	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "minio操作失败", err)
		return
	}

	// minio的父文件夹如果被删了，要创建回来
	err = miniox.AddFolder("timerme", uuid+cloud_disk_infra.GetPathWithId(filex.FolderId)+"/")
	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "minio操作失败", err)
		return
	}
	// 提交事务
	if err = tx.Commit().Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "提交事务失败", err)
		return
	}

	libx.Ok(c, "文件删除成功", nil)
}
