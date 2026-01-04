package oss_handler

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_dto"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_entity"
	"net/http"
	"strconv"
	"strings"
)

func AddFolder(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req cloud_disk_dto.AddFolderReq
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

	// 特殊处理根目录ID为0的情况
	if req.ParentFolderId != 0 {
		// 检查父文件夹是否存在
		var parentFolder cloud_disk_entity.Folder
		if err := dbx.DB.Where("id = ? and uid=?", req.ParentFolderId, uid).First(&parentFolder).Error; err != nil {
			libx.Err(c, http.StatusBadRequest, "父文件夹不存在", err)
			return
		}
	}

	newFolder := cloud_disk_entity.Folder{
		Name:           req.Name,
		Uid:            uid,
		ParentFolderId: req.ParentFolderId,
	}

	// 开始数据库事务
	tx := dbx.DB.Begin()

	// 检查文件夹是否已存在
	if err := tx.Where("uid = ? and parent_folder_id = ? and name = ?", uid, req.ParentFolderId, req.Name).First(&newFolder).Error; err == nil {
		tx.Rollback()
		libx.Err(c, http.StatusBadRequest, "该文件夹已存在，请勿重复创建", nil)
		return
	}

	// 创建文件夹记录到数据库
	if err := tx.Create(&newFolder).Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "数据库操作失败", err)
		return
	}

	// 构建文件夹路径
	var folderPath string
	var uuid string
	uuid = strconv.Itoa(int(uid))
	if req.ParentFolderId == 0 {
		folderPath = uuid + "/" + newFolder.Name + "/"
	} else {
		folderPath = newFolder.Name + "/"
		currentFolder := newFolder
		for currentFolder.ParentFolderId != 0 {
			// 查询父文件夹
			var parentFolder cloud_disk_entity.Folder
			if err := tx.Where("id = ? and uid=?", currentFolder.ParentFolderId, uid).First(&parentFolder).Error; err != nil {
				tx.Rollback()
				libx.Err(c, http.StatusInternalServerError, "查询父文件夹失败", err)
				return
			}
			// 将父文件夹名称添加到路径前
			folderPath = parentFolder.Name + "/" + folderPath
			// 更新currentFolder为父文件夹，继续向上查询
			currentFolder = parentFolder
		}
		folderPath = uuid + "/" + folderPath
	}

	// 在七牛云上模拟创建文件夹
	putPolicy := storage.PutPolicy{
		Scope: bucket,
	}
	mac := qbox.NewMac(accessKey, secretKey)
	upToken := putPolicy.UploadToken(mac)

	// 上传一个0字节的文件来模拟创建文件夹
	formUploader := storage.NewFormUploader(&storage.Config{})
	ret := storage.PutRet{}

	err = formUploader.Put(context.Background(), &ret, upToken, folderPath+"folder_init_file", strings.NewReader(""), int64(len([]byte(""))), nil)
	if err != nil {
		tx.Rollback() // 回滚数据库事务
		libx.Err(c, http.StatusInternalServerError, "创建文件夹失败", err)
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "提交事务失败", err)
		return
	}

	// 成功后的处理代码
	libx.Ok(c, "文件夹创建成功", nil)
}

func DeleteFolder(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req cloud_disk_dto.DeleteFolderReq
	if err = c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.Id == 0 {
		libx.Err(c, http.StatusBadRequest, "文件夹ID不能为0", nil)
		return
	}

	// 3. 业务逻辑
	uid := libx.Uid(c)

	// 开始数据库事务
	tx := dbx.DB.Begin()

	// 检查文件夹是否存在
	var folder cloud_disk_entity.Folder
	if err := tx.Where("id = ? and uid = ?", req.Id, uid).First(&folder).Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusBadRequest, "文件夹不存在或无权限删除", err)
		return
	}

	// 构建文件夹路径
	var folderPath string
	var uuid string
	uuid = strconv.Itoa(int(uid))
	if folder.ParentFolderId == 0 {
		folderPath = uuid + "/" + folder.Name + "/"
	} else {
		folderPath = folder.Name + "/"
		currentFolder := folder
		for currentFolder.ParentFolderId != 0 {
			// 查询父文件夹
			var parentFolder cloud_disk_entity.Folder
			if err := tx.Where("id = ? and uid=?", currentFolder.ParentFolderId, uid).First(&parentFolder).Error; err != nil {
				tx.Rollback()
				libx.Err(c, http.StatusInternalServerError, "查询父文件夹失败", err)
				return
			}
			// 将父文件夹名称添加到路径前
			folderPath = parentFolder.Name + "/" + folderPath
			// 更新currentFolder为父文件夹，继续向上查询
			currentFolder = parentFolder
		}
		folderPath = uuid + "/" + folderPath
	}

	newfileName := folderPath + "folder_init_file"

	// 初始化七牛云管理客户端
	mac := qbox.NewMac(accessKey, secretKey)
	cfg := storage.Config{
		// 空间对应的机房（华东、华北、华南等）
		Zone: &storage.ZoneHuanan,
	}
	bucketManager := storage.NewBucketManager(mac, &cfg)

	// 删除文件
	err = bucketManager.Delete(bucket, newfileName)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "删除文件失败：", err)
		return
	}

	// 在七牛云上删除文件夹（注意：七牛云不支持直接删除文件夹，需要删除文件夹内的所有文件）

	// 检查文件夹是否为空
	var count int64
	if err := tx.Model(&cloud_disk_entity.Folder{}).Where("parent_folder_id = ?", req.Id).Count(&count).Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "检查文件夹是否为空失败", err)
		return
	}
	if count > 0 {
		tx.Rollback()
		libx.Err(c, http.StatusBadRequest, "文件夹不为空，无法删除", nil)
		return
	}

	// 删除文件夹记录
	if err := tx.Delete(&folder).Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "删除文件夹失败", err)
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "提交事务失败", err)
		return
	}

	// 成功后的处理代码
	libx.Ok(c, "文件夹删除成功", nil)
}

func GetSonFolders(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req cloud_disk_dto.GetSonFoldersReq

	if err = c.ShouldBindQuery(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 3. 业务逻辑
	uid := libx.Uid(c)
	var folders []cloud_disk_entity.Folder
	var parentFolder cloud_disk_entity.Folder

	if req.Id != 0 {
		affected := dbx.DB.Where("id = ? and uid=?", req.Id, uid).First(&parentFolder).RowsAffected
		if affected == 0 {
			libx.Err(c, http.StatusBadRequest, "父文件夹不存在", nil)
			return
		}
	}

	affected := dbx.DB.Where("parent_folder_id = ? and uid=?", req.Id, uid).Find(&folders).RowsAffected
	if affected == 0 {
		//libx.Err(c, http.StatusBadRequest, "找不到子文件夹", nil)
		//return
	}
	parentFolderId := parentFolder.ParentFolderId

	libx.Ok(c, "获取子文件夹成功", gin.H{
		"folders":             folders,
		"current_folder_id":   req.Id,
		"parent_folder_id":    parentFolderId,
		"current_folder_name": parentFolder.Name,
	})
}
