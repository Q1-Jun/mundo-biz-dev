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
	"github.com/yuuki798/TimerMe3/internal/app/oss/oss_dto"
	"net/http"
	"strconv"
)

// 配置七牛云的AccessKey和SecretKey
const (
	accessKey = "NUXWENDvua28JQvay2JBCmuNbvHUntKo6P8h3lts" // 替换为你的AccessKey
	secretKey = "yk8gvxyt-5YChR_-rqfCBI2n3ctDm19QA_ChZPCE" // 替换为你的SecretKey
	bucket    = "timerme"                                  // 替换为你的存储空间名称
)

func OssPut(c *gin.Context) {
	// 从请求中获取上传的文件
	var err error
	var req cloud_disk_dto.AddFileReq
	if err = c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	file, err := c.FormFile("file") // "file" 是前端上传文件的字段名
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "获取文件失败：", err)
		return
	}

	// 打开文件
	fileReader, err := file.Open()
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "打开文件失败：", err)
		return
	}
	defer fileReader.Close()

	// 初始化上传凭证
	putPolicy := storage.PutPolicy{
		Scope: bucket,
	}
	mac := qbox.NewMac(accessKey, secretKey)
	upToken := putPolicy.UploadToken(mac)

	// 配置上传参数
	cfg := storage.Config{}
	// 空间对应的机房（华东、华北、华南等）
	cfg.Zone = &storage.ZoneHuanan
	// 是否使用HTTPS域名
	cfg.UseHTTPS = false
	// 上传是否使用CDN加速
	cfg.UseCdnDomains = false

	// 创建表单上传的对象
	formUploader := storage.NewFormUploader(&cfg)
	ret := storage.PutRet{}

	// 在数据库中查找文件记录
	var folder cloud_disk_entity.Folder
	if err := dbx.DB.Table("folders").Where("id = ? AND uid = ?", req.FolderId, libx.Uid(c)).First(&folder).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "文件夹查找失败：", err)
		return
	}

	newFolder := cloud_disk_entity.Folder{
		Name:           folder.Name,
		Uid:            libx.Uid(c),
		ParentFolderId: folder.ParentFolderId,
	}

	// 构建包含用户名的文件路径
	// 构建文件夹路径
	uid := libx.Uid(c)
	var folderPath string
	var uuid string
	uuid = strconv.Itoa(int(uid))
	if folder.ParentFolderId == 0 {
		folderPath = uuid + "/" + newFolder.Name + "/"
	} else {
		folderPath = newFolder.Name + "/"
		currentFolder := newFolder
		for currentFolder.ParentFolderId != 0 {
			// 查询父文件夹
			var parentFolder cloud_disk_entity.Folder
			if err := dbx.DB.Where("id = ? and uid=?", currentFolder.ParentFolderId, uid).First(&parentFolder).Error; err != nil {
				dbx.DB.Rollback()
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
	filePath := folderPath + file.Filename

	// 上传文件到七牛云
	err = formUploader.Put(context.Background(), &ret, upToken, filePath, fileReader, file.Size, nil)
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "上传文件到七牛云失败：", err)
		return
	}

	var newfile cloud_disk_entity.File
	newfile.Uid = libx.Uid(c)
	newfile.FolderId = req.FolderId
	newfile.Name = file.Filename
	newfile.MineType = file.Header.Get("Content-Type") // 获取文件的MIME类型
	newfile.Size = file.Size
	newfile.Hotness = 0 // 假设初始热度为0

	err = dbx.DB.Create(&newfile).Error
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "数据库操作失败：", err)
		return
	}

	// 打印返回的结果
	libx.Ok(c, "上传成功", gin.H{
		"文件Key":  ret.Key,
		"文件Hash": ret.Hash,
	})
}

func OssGet(c *gin.Context) {
	// 初始化请求结构体
	var req oss_dto.DownloadRequest

	// 从请求中获取JSON格式的文件名参数
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "解析JSON失败：", err)
		return
	}

	fileName := req.FileName
	if fileName == "" {
		libx.Err(c, http.StatusBadRequest, "文件名不能为空", nil)
		return
	}

	// 初始化下载凭证
	mac := qbox.NewMac(accessKey, secretKey)
	domain := "oss.altar-echo.top" // 替换为你的七牛云存储空间对应的域名
	privateBucket := false         // 如果是私有空间，设置为true

	// 在数据库中查找文件记录
	var file cloud_disk_entity.File
	if err := dbx.DB.Table("files").Where("name = ? AND uid = ?", fileName, libx.Uid(c)).First(&file).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "文件查找失败：", err)
		return
	}

	// 在数据库中查找文件记录
	var folder cloud_disk_entity.Folder
	if err := dbx.DB.Table("folders").Where("id = ? AND uid = ?", file.FolderId, libx.Uid(c)).First(&folder).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "文件查找失败：", err)
		return
	}

	newFolder := cloud_disk_entity.Folder{
		Name:           folder.Name,
		Uid:            libx.Uid(c),
		ParentFolderId: folder.ParentFolderId,
	}

	// 构建包含用户名的文件路径
	// 构建文件夹路径
	uid := libx.Uid(c)
	var folderPath string
	var uuid string
	uuid = strconv.Itoa(int(uid))
	if folder.ParentFolderId == 0 {
		folderPath = uuid + "/" + newFolder.Name + "/"
	} else {
		folderPath = newFolder.Name + "/"
		currentFolder := newFolder
		for currentFolder.ParentFolderId != 0 {
			// 查询父文件夹
			var parentFolder cloud_disk_entity.Folder
			if err := dbx.DB.Where("id = ? and uid=?", currentFolder.ParentFolderId, uid).First(&parentFolder).Error; err != nil {
				dbx.DB.Rollback()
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
	newfileName := folderPath + fileName

	// 更新文件的hotness字段
	file.Hotness++
	if err := dbx.DB.Save(&file).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "更新文件热度失败：", err)
		return
	}

	if privateBucket {
		// 生成下载链接
		downloadUrl := storage.MakePrivateURL(mac, domain, newfileName, 3600) // 有效期1小时
		libx.Ok(c, "下载链接生成成功", gin.H{
			"下载链接": downloadUrl,
		})
	} else {
		// 公开空间直接返回文件的URL
		downloadUrl := storage.MakePublicURL(domain, newfileName)
		libx.Ok(c, "下载链接生成成功", gin.H{
			"下载链接": downloadUrl,
		})
	}

	// 如果需要直接返回文件内容，可以使用以下代码
	/*
		resp, err := http.Get(downloadUrl)
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, "下载文件失败：", err)
			return
		}
		defer resp.Body.Close()

		// 设置响应的Header
		c.Header("Content-Type", resp.Header.Get("Content-Type"))
		c.Header("Content-Disposition", "attachment; filename=\""+newfileName+"\"")

		// 将文件内容作为响应发送
		_, err = io.Copy(c.Writer, resp.Body)
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, "发送文件失败：", err)
			return
		}
	*/
}

func OssDelete(c *gin.Context) {
	// 初始化请求结构体
	var req oss_dto.DeleteRequest

	// 从请求中获取JSON格式的文件名参数
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "解析JSON失败：", err)
		return
	}

	fileName := req.FileName
	if fileName == "" {
		libx.Err(c, http.StatusBadRequest, "文件名不能为空", nil)
		return
	}

	// 在数据库中查找文件记录
	var dfile cloud_disk_entity.File
	if err := dbx.DB.Table("files").Where("name = ? AND uid = ?", fileName, libx.Uid(c)).First(&dfile).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "文件查找失败：", err)
		return
	}

	// 在数据库中查找文件记录
	var folder cloud_disk_entity.Folder
	if err := dbx.DB.Table("folders").Where("id = ? AND uid = ?", dfile.FolderId, libx.Uid(c)).First(&folder).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "文件夹查找失败：", err)
		return
	}

	newFolder := cloud_disk_entity.Folder{
		Name:           folder.Name,
		Uid:            libx.Uid(c),
		ParentFolderId: folder.ParentFolderId,
	}

	// 构建包含用户名的文件路径
	// 构建文件夹路径
	uid := libx.Uid(c)
	var folderPath string
	var uuid string
	uuid = strconv.Itoa(int(uid))
	if folder.ParentFolderId == 0 {
		folderPath = uuid + "/" + newFolder.Name + "/"
	} else {
		folderPath = newFolder.Name + "/"
		currentFolder := newFolder
		for currentFolder.ParentFolderId != 0 {
			// 查询父文件夹
			var parentFolder cloud_disk_entity.Folder
			if err := dbx.DB.Where("id = ? and uid=?", currentFolder.ParentFolderId, uid).First(&parentFolder).Error; err != nil {
				dbx.DB.Rollback()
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
	newfileName := folderPath + fileName

	// 初始化七牛云管理客户端
	mac := qbox.NewMac(accessKey, secretKey)
	cfg := storage.Config{
		// 空间对应的机房（华东、华北、华南等）
		Zone: &storage.ZoneHuanan,
	}
	bucketManager := storage.NewBucketManager(mac, &cfg)

	// 删除文件
	err := bucketManager.Delete(bucket, newfileName)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "删除文件失败：", err)
		return
	}

	uid = libx.Uid(c)
	var newfile cloud_disk_entity.File
	newfile.Uid = uid

	affected := dbx.DB.Table("files").Where("name = ? and uid=?", req.FileName, uid).First(&newfile).RowsAffected
	if affected == 0 {
		libx.Err(c, http.StatusBadRequest, "文件不存在", nil)
		return
	}

	err = dbx.DB.Delete(&newfile).Error
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "数据库操作失败：", err)
		return
	}

	libx.Ok(c, "文件删除成功", gin.H{
		"文件名": newfileName,
	})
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
