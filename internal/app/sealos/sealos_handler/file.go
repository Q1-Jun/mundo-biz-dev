package sealos_handler

import (
	"fmt"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_infra"
	"github.com/yuuki798/TimerMe3/internal/app/sealos/sealos_dto"
	"github.com/yuuki798/TimerMe3/internal/app/sealos/sealos_entity"
	"io"
	"net/http"
	"regexp"
	"time"
)

func AddFile(c *gin.Context) {
	// 1. 获取参数
	var req sealos_dto.AddFileReq
	if err := c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 获取上传的文件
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

	// 校验文件名格式 - 格式为: 20230601_report.pdf
	// 校验文件名格式 - 只校验前面的日期部分（YYYYMMDD）
	matched, err := regexp.MatchString(`^\d{8}_.+`, req.Name)
	if err != nil || !matched {
		libx.Err(c, http.StatusBadRequest, "文件名格式不正确，请使用格式：YYYYMMDD_描述.扩展名（例如：20230601_report.pdf）", nil)
		return
	}

	// 进一步校验日期部分是否有效
	if len(req.Name) >= 8 {
		dateStr := req.Name[:8]
		_, err := time.Parse("20060102", dateStr)
		if err != nil {
			libx.Err(c, http.StatusBadRequest, "文件名中的日期部分无效，请使用有效的YYYYMMDD格式日期", nil)
			return
		}
	}

	file, err := fileHeader.Open()
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "无法打开文件", err)
		return
	}
	defer file.Close()

	// 3. 业务逻辑
	uid := libx.Uid(c)

	// 检查是否已存在同名文件
	var existingFile sealos_entity.File
	affected := dbx.DB.Where("uid = ? AND folder_id = ? AND name = ?", uid, req.FolderId, req.Name).First(&existingFile).RowsAffected
	if affected > 0 {
		libx.Err(c, http.StatusBadRequest, "该文件名已存在，请勿重复上传", nil)
		return
	}

	// 准备文件实体
	newFile := sealos_entity.File{
		Uid:      uid,
		FolderId: req.FolderId,
		Name:     req.Name,
		MineType: fileHeader.Header.Get("Content-Type"),
		Size:     fileHeader.Size,
		Hotness:  0,
	}

	// 生成对象存储的路径 - 直接使用文件夹路径+文件名
	objectKey := fmt.Sprintf("%s/%s",
		cloud_disk_infra.GetPathWithId(req.FolderId),
		req.Name)

	// 开始数据库事务
	tx := dbx.DB.Begin()

	// 1. 创建数据库记录
	if err := tx.Create(&newFile).Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "数据库操作失败", err)
		return
	}

	// 2. 上传文件到Sealos对象存储
	config := &aws.Config{
		Endpoint:         aws.String(Endpoint),
		Region:           aws.String(Region),
		Credentials:      credentials.NewStaticCredentials(AccessKeyID, SecretAccessKey, ""),
		S3ForcePathStyle: aws.Bool(true),
	}

	sess, err := session.NewSession(config)
	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "创建存储会话失败", err)
		return
	}

	// 重置文件读取位置
	if seeker, ok := file.(io.Seeker); ok {
		seeker.Seek(0, io.SeekStart)
	}

	uploader := s3manager.NewUploader(sess)
	_, err = uploader.Upload(&s3manager.UploadInput{
		Bucket:      aws.String(BucketName),
		Key:         aws.String(objectKey),
		Body:        file,
		ContentType: aws.String(newFile.MineType),
	})

	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "文件上传失败", err)
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "提交事务失败", err)
		return
	}

	libx.Ok(c, "文件上传成功", gin.H{
		"file_id": newFile.ID,
		"name":    newFile.Name,
		"size":    newFile.Size,
		"path":    objectKey,
	})
}

func GetFilesFromFolder(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req sealos_dto.GetSonFoldersReq

	if err = c.ShouldBindQuery(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// Set default pagination values if not provided
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10 // Default page size
	}

	// Validate sortby parameter
	if req.SortBy != "" && req.SortBy != "new" && req.SortBy != "hot" {
		libx.Err(c, http.StatusBadRequest, "sortby参数必须是'new'或'hot'", nil)
		return
	}

	// 3. 业务逻辑
	uid := libx.Uid(c)
	var folders []sealos_entity.Folder
	var filesNew []sealos_entity.File // 按创建时间排序
	var filesHot []sealos_entity.File // 按热度排序

	// 获取当前文件夹信息
	var currentFolderName string = "" // 默认空字符串
	if req.Id != 0 {
		affected := dbx.DB.Where("id = ? and uid=?", req.Id, uid).Find(&folders).RowsAffected
		if affected == 0 {
			libx.Err(c, http.StatusBadRequest, "文件夹不存在", nil)
			return
		}

		// 获取当前文件夹名称
		if len(folders) > 0 {
			currentFolderName = folders[0].Name // 假设Folder结构体中有Name字段
		}
	}

	// Calculate offset for pagination
	offset := (req.Page - 1) * req.PageSize

	// Get total count of files for pagination info
	var totalCount int64
	if err := dbx.DB.Model(&sealos_entity.File{}).
		Where("folder_id = ? and uid=?", req.Id, uid).
		Count(&totalCount).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取文件总数失败", err)
		return
	}

	// Calculate total pages
	totalPages := totalCount / int64(req.PageSize)
	if totalCount%int64(req.PageSize) > 0 {
		totalPages++
	}

	// 根据sortby参数决定查询哪些数据
	responseData := gin.H{
		"pagination": gin.H{
			"page":        req.Page,
			"page_size":   req.PageSize,
			"total":       totalCount,
			"total_pages": totalPages,
		},
		"current_folder_id": req.Id,
		"category":          currentFolderName, // 添加文件夹名称到响应
	}

	var parentFolderId uint
	if len(folders) > 0 {
		parentFolderId = folders[0].ParentFolderId
	}
	responseData["parent_folder_id"] = parentFolderId

	switch req.SortBy {
	case "new":
		// 文件名的样式为20230601_report.pdf
		// 按文件名前8位数字（YYYYMMDD）降序排列
		if err := dbx.DB.Where("folder_id = ? and uid=?", req.Id, uid).
			Order("SUBSTRING(name, 1, 8) DESC"). // 提取前8位数字并降序
			Offset(offset).
			Limit(req.PageSize).
			Find(&filesNew).Error; err != nil {
			libx.Err(c, http.StatusInternalServerError, "获取文件失败", err)
			return
		}
		responseData["sortby"] = gin.H{
			"new": filesNew,
		}

	case "hot":
		// 只获取按热度降序排列的文件 (分页)
		if err := dbx.DB.Where("folder_id = ? and uid=?", req.Id, uid).
			Order("hotness DESC").
			Offset(offset).
			Limit(req.PageSize).
			Find(&filesHot).Error; err != nil {
			libx.Err(c, http.StatusInternalServerError, "获取文件失败", err)
			return
		}
		responseData["sortby"] = gin.H{
			"hot": filesHot,
		}

	default:
		// 默认情况：获取两种排序方式的数据
		if err := dbx.DB.Where("folder_id = ? and uid=?", req.Id, uid).
			Order("created_at DESC").
			Offset(offset).
			Limit(req.PageSize).
			Find(&filesNew).Error; err != nil {
			libx.Err(c, http.StatusInternalServerError, "获取文件失败", err)
			return
		}

		if err := dbx.DB.Where("folder_id = ? and uid=?", req.Id, uid).
			Order("hotness DESC").
			Offset(offset).
			Limit(req.PageSize).
			Find(&filesHot).Error; err != nil {
			libx.Err(c, http.StatusInternalServerError, "获取文件失败", err)
			return
		}

		responseData["sortby"] = gin.H{
			"new": filesNew,
			"hot": filesHot,
		}
	}

	libx.Ok(c, "获取文件成功", responseData)
}

// 在 sealos_handler 包中添加以下函数

func UpdateFileName(c *gin.Context) {
	// 1. 获取参数
	var req sealos_dto.UpdateFileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.Id == 0 {
		libx.Err(c, http.StatusBadRequest, "文件ID不能为空", nil)
		return
	}
	if req.Name == "" {
		libx.Err(c, http.StatusBadRequest, "文件名不能为空", nil)
		return
	}

	// 3. 业务逻辑
	uid := libx.Uid(c)

	// 检查文件是否存在并属于当前用户
	var file sealos_entity.File
	if err := dbx.DB.Where("id = ? AND uid = ?", req.Id, uid).First(&file).Error; err != nil {
		libx.Err(c, http.StatusNotFound, "文件不存在或无权访问", err)
		return
	}

	// 检查新文件名是否已存在
	var existingFile sealos_entity.File
	affected := dbx.DB.Where("uid = ? AND folder_id = ? AND name = ? AND id != ?",
		uid, file.FolderId, req.Name, req.Id).First(&existingFile).RowsAffected
	if affected > 0 {
		libx.Err(c, http.StatusBadRequest, "该文件名已存在，请使用其他名称", nil)
		return
	}

	// 记录旧文件名和路径
	oldName := file.Name
	oldPath := cloud_disk_infra.GetPathWithId(file.FolderId) + "/" + oldName
	newPath := cloud_disk_infra.GetPathWithId(file.FolderId) + "/" + req.Name

	// 开始数据库事务
	tx := dbx.DB.Begin()

	// 1. 更新数据库中的文件名
	file.Name = req.Name
	if err := tx.Save(&file).Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "更新文件名失败", err)
		return
	}

	// 2. 在对象存储中重命名文件
	config := &aws.Config{
		Endpoint:         aws.String(Endpoint),
		Region:           aws.String(Region),
		Credentials:      credentials.NewStaticCredentials(AccessKeyID, SecretAccessKey, ""),
		S3ForcePathStyle: aws.Bool(true),
	}

	sess, err := session.NewSession(config)
	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "创建存储会话失败", err)
		return
	}

	svc := s3.New(sess)

	// 在S3中复制文件到新名称
	_, err = svc.CopyObject(&s3.CopyObjectInput{
		Bucket:     aws.String(BucketName),
		CopySource: aws.String(BucketName + "/" + oldPath),
		Key:        aws.String(newPath),
	})

	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "文件重命名失败", err)
		return
	}

	// 删除旧文件
	_, err = svc.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(BucketName),
		Key:    aws.String(oldPath),
	})

	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "删除旧文件失败", err)
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "提交事务失败", err)
		return
	}

	libx.Ok(c, "文件名修改成功", gin.H{
		"file_id": file.ID,
		"name":    file.Name,
	})
}

func DeleteFile(c *gin.Context) {
	// 1. 获取参数
	var req sealos_dto.DeleteFileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.Id == 0 {
		libx.Err(c, http.StatusBadRequest, "文件ID不能为空", nil)
		return
	}

	// 3. 业务逻辑
	uid := libx.Uid(c)

	// 检查文件是否存在并属于当前用户
	var file sealos_entity.File
	if err := dbx.DB.Where("id = ? AND uid = ?", req.Id, uid).First(&file).Error; err != nil {
		libx.Err(c, http.StatusNotFound, "文件不存在或无权访问", err)
		return
	}

	// 获取文件在对象存储中的路径
	objectKey := cloud_disk_infra.GetPathWithId(file.FolderId) + "/" + file.Name

	// 开始数据库事务
	tx := dbx.DB.Begin()

	// 1. 从数据库删除文件记录
	if err := tx.Delete(&file).Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "数据库删除失败", err)
		return
	}

	// 2. 从对象存储删除文件
	config := &aws.Config{
		Endpoint:         aws.String(Endpoint),
		Region:           aws.String(Region),
		Credentials:      credentials.NewStaticCredentials(AccessKeyID, SecretAccessKey, ""),
		S3ForcePathStyle: aws.Bool(true),
	}

	sess, err := session.NewSession(config)
	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "创建存储会话失败", err)
		return
	}

	svc := s3.New(sess)
	_, err = svc.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(BucketName),
		Key:    aws.String(objectKey),
	})

	if err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "对象存储删除失败", err)
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		libx.Err(c, http.StatusInternalServerError, "提交事务失败", err)
		return
	}

	libx.Ok(c, "文件删除成功", nil)
}
