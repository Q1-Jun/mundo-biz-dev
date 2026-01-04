package sealos_handler

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/sealos/sealos_dto"
	"github.com/yuuki798/TimerMe3/internal/app/sealos/sealos_entity"
	"gorm.io/gorm"
	"log"
	"strings"
	"time"
)

// 环界云对象存储配置
const (
	Endpoint        = "https://objectstorageapi.bja.sealos.run" // 使用外部端点
	AccessKeyID     = "gmpplimb"                                // 你的Access Key
	SecretAccessKey = "4z2wt5ztf8tsjqj7"                        // 你的Secret Key
	Region          = "us-east-1"                               // 通常可以使用默认区域
	BucketName      = "gmpplimb-timerme"                        // 替换为你的存储桶名称
	PresignExpire   = 15 * time.Minute                          // 预签名URL有效期
)

// 获取文件的完整路径
func GetFullFilePath(fileId uint) (string, error) {
	var file sealos_entity.File
	if err := dbx.DB.First(&file, fileId).Error; err != nil {
		return "", err
	}

	var pathSegments []string
	pathSegments = append(pathSegments, file.Name)

	// 递归查找父文件夹
	currentFolderId := file.FolderId
	for currentFolderId != 0 {
		var folder sealos_entity.Folder
		if err := dbx.DB.First(&folder, currentFolderId).Error; err != nil {
			return "", err
		}
		pathSegments = append([]string{folder.Name}, pathSegments...)
		currentFolderId = folder.ParentFolderId
	}

	return strings.Join(pathSegments, "/"), nil
}

// 生成预签名URL
func GenerateDownloadURL(c *gin.Context) {
	// 1. 解析请求参数
	var req sealos_dto.DownloadFilesReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Fail(c, "无效的请求参数", gin.H{"error": err.Error()})
		return
	}

	// 2. 获取文件信息
	var file sealos_entity.File
	if err := dbx.DB.First(&file, req.FileId).Error; err != nil {
		libx.Fail(c, "文件不存在", gin.H{"error": err.Error()})
		return
	}

	// 3. 生成完整文件路径
	objectKey, err := GetFullFilePath(req.FileId)
	if err != nil {
		libx.Fail(c, "获取文件路径失败", gin.H{"error": err.Error()})
		return
	}

	// 4. 更新文件热度(原子操作)
	if err := dbx.DB.Model(&file).
		Update("hotness", gorm.Expr("hotness + 1")).Error; err != nil {
		libx.Fail(c, "更新文件热度失败", gin.H{"error": err.Error()})
		return
	}

	// 5. 创建S3会话
	config := &aws.Config{
		Endpoint:         aws.String(Endpoint),
		Region:           aws.String(Region),
		Credentials:      credentials.NewStaticCredentials(AccessKeyID, SecretAccessKey, ""),
		S3ForcePathStyle: aws.Bool(true),
	}

	sess, err := session.NewSession(config)
	if err != nil {
		libx.Fail(c, "创建会话失败", gin.H{"error": err.Error()})
		return
	}

	// 6. 生成预签名URL
	url, err := GeneratePresignedURL(sess, BucketName, objectKey)
	if err != nil {
		libx.Fail(c, "生成下载链接失败", gin.H{"error": err.Error()})
		return
	}

	log.Printf("为文件ID %d 生成下载链接: %s", req.FileId, url)

	libx.Ok(c, "生成下载链接成功", gin.H{
		"downloadUrl": url,
		"expiresAt":   time.Now().Add(PresignExpire).Format(time.RFC3339),
		"fileInfo": gin.H{
			"id":      file.ID,
			"name":    file.Name,
			"size":    file.Size,
			"hotness": file.Hotness + 1, // 显示更新后的值
		},
	})
}

// GeneratePresignedURL 函数保持不变
func GeneratePresignedURL(sess *session.Session, bucket, key string) (string, error) {
	svc := s3.New(sess)
	req, _ := svc.GetObjectRequest(&s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	return req.Presign(PresignExpire)
}

// 可预览的文件类型
var previewableTypes = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/gif":       true,
	"image/webp":      true,
	"application/pdf": true,
	"text/plain":      true,
}

// 生成文件预览URL
func GeneratePreviewURL(c *gin.Context) {
	// 1. 解析请求参数
	var req sealos_dto.DownloadFilesReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Fail(c, "无效的请求参数", gin.H{"error": err.Error()})
		return
	}

	// 2. 获取文件信息
	var file sealos_entity.File
	if err := dbx.DB.First(&file, req.FileId).Error; err != nil {
		libx.Fail(c, "文件不存在", gin.H{"error": err.Error()})
		return
	}

	// 3. 检查文件类型是否支持预览
	if !previewableTypes[file.MineType] {
		libx.Fail(c, "文件类型不支持预览", gin.H{
			"fileType": file.MineType,
			"message":  "仅支持预览图片、PDF和文本文件",
		})
		return
	}

	// 4. 生成完整文件路径
	objectKey, err := GetFullFilePath(req.FileId)
	if err != nil {
		libx.Fail(c, "获取文件路径失败", gin.H{"error": err.Error()})
		return
	}

	// 5. 创建S3会话
	config := &aws.Config{
		Endpoint:         aws.String(Endpoint),
		Region:           aws.String(Region),
		Credentials:      credentials.NewStaticCredentials(AccessKeyID, SecretAccessKey, ""),
		S3ForcePathStyle: aws.Bool(true),
	}

	sess, err := session.NewSession(config)
	if err != nil {
		libx.Fail(c, "创建会话失败", gin.H{"error": err.Error()})
		return
	}

	// 6. 生成预签名URL - 添加响应内容类型头以确保正确预览
	url, err := GeneratePreviewPresignedURL(sess, BucketName, objectKey, file.MineType)
	if err != nil {
		libx.Fail(c, "生成预览链接失败", gin.H{"error": err.Error()})
		return
	}

	log.Printf("为文件ID %d 生成预览链接: %s", req.FileId, url)

	libx.Ok(c, "生成预览链接成功", gin.H{
		"previewUrl": url,
		"expiresAt":  time.Now().Add(PresignExpire).Format(time.RFC3339),
		"fileInfo": gin.H{
			"id":          file.ID,
			"name":        file.Name,
			"size":        file.Size,
			"contentType": file.MineType,
		},
	})
}

// GeneratePreviewPresignedURL 生成用于预览的预签名URL
func GeneratePreviewPresignedURL(sess *session.Session, bucket, key, contentType string) (string, error) {
	svc := s3.New(sess)
	req, _ := svc.GetObjectRequest(&s3.GetObjectInput{
		Bucket:                     aws.String(bucket),
		Key:                        aws.String(key),
		ResponseContentType:        aws.String(contentType),
		ResponseContentDisposition: aws.String("inline"), // 关键参数，表示在浏览器中内联显示
	})
	return req.Presign(PresignExpire)
}
