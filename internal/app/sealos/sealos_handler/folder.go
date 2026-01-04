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
	"net/http"
	"strings"
)

// CreateFolderHandler 创建文件夹处理函数
func CreateFolderHandler(c *gin.Context) {
	// 1. 解析请求参数
	var req sealos_dto.AddFolderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Fail(c, "无效的请求参数", gin.H{"error": err.Error()})
		return
	}

	// 获取当前用户ID
	currentUid := libx.Uid(c)

	// 2. 验证父文件夹(如果提供了父文件夹ID)
	var parentPath string
	if req.ParentFolderId != 0 {
		// 获取父文件夹并验证权限
		parentFolder, err := getFolderById(req.ParentFolderId)
		if err != nil {
			libx.Fail(c, "获取父文件夹信息失败", gin.H{"error": err.Error()})
			return
		}
		if parentFolder.Uid != currentUid {
			libx.Fail(c, "无权限在此文件夹下创建子文件夹", nil)
			return
		}
		parentPath = getFolderPath(parentFolder)

		// 确保父路径以/结尾
		if !strings.HasSuffix(parentPath, "/") {
			parentPath += "/"
		}
	}

	// 3. 检查同名文件夹是否已存在
	var count int64
	if err := dbx.DB.Model(&sealos_entity.Folder{}).
		Where("uid = ? AND parent_folder_id = ? AND name = ?", currentUid, req.ParentFolderId, req.Name).
		Count(&count).Error; err != nil {
		libx.Fail(c, "检查文件夹名称失败", gin.H{"error": err.Error()})
		return
	}
	if count > 0 {
		libx.Fail(c, "该名称的文件夹已存在", nil)
		return
	}

	// 4. 创建文件夹实体
	folder := sealos_entity.Folder{
		Uid:            currentUid,
		Name:           req.Name,
		ParentFolderId: req.ParentFolderId,
	}

	// 使用事务处理数据库和对象存储操作
	tx := dbx.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 5. 保存到数据库
	if err := tx.Create(&folder).Error; err != nil {
		tx.Rollback()
		libx.Fail(c, "创建文件夹记录失败", gin.H{"error": err.Error()})
		return
	}

	// 6. 在对象存储中创建"文件夹"
	folderKey := parentPath + req.Name + "/"
	if err := createFolderInObjectStorage(folderKey); err != nil {
		tx.Rollback()
		libx.Fail(c, "在对象存储中创建文件夹失败", gin.H{"error": err.Error()})
		return
	}

	// 提交事务
	tx.Commit()

	libx.Ok(c, "文件夹创建成功", gin.H{
		"folder_id":  folder.ID,
		"folder_key": folderKey,
	})
}

// ListFolderContentsHandler 列出文件夹内容
func ListFolderContentsHandler(c *gin.Context) {
	// 1. 解析请求参数
	var req sealos_dto.ListFolderContentsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Fail(c, "无效的请求参数", gin.H{"error": err.Error()})
		return
	}

	// 2. 获取文件夹路径
	var folderPath string
	if req.FolderId != 0 {
		folder, err := getFolderById(req.FolderId)
		if err != nil {
			libx.Fail(c, "获取文件夹信息失败", gin.H{"error": err.Error()})
			return
		}
		folderPath = getFolderPath(folder)
	}

	// 3. 从对象存储列出内容
	contents, err := listFolderContents(folderPath)
	if err != nil {
		libx.Fail(c, "获取文件夹内容失败", gin.H{"error": err.Error()})
		return
	}

	// 4. 从数据库获取子文件夹信息
	var subFolders []sealos_entity.Folder
	if err := dbx.DB.Where("parent_folder_id = ?", req.FolderId).Find(&subFolders).Error; err != nil {
		libx.Fail(c, "获取子文件夹列表失败", gin.H{"error": err.Error()})
		return
	}

	libx.Ok(c, "获取文件夹内容成功", gin.H{
		"files":      contents.Files,
		"folders":    subFolders,
		"folderPath": folderPath,
	})
}

// UpdateFolderNameHandler 更新文件夹名称处理函数
func UpdateFolderNameHandler(c *gin.Context) {
	// 1. 解析请求参数
	var req sealos_dto.UpdateFolderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Fail(c, "无效的请求参数", gin.H{"error": err.Error()})
		return
	}

	// 获取当前用户ID
	currentUid := libx.Uid(c)

	// 2. 获取要修改的文件夹信息
	folder, err := getFolderById(req.Id)
	if err != nil {
		libx.Fail(c, "获取文件夹信息失败", gin.H{"error": err.Error()})
		return
	}

	// 3. 验证权限
	if folder.Uid != currentUid {
		libx.Fail(c, "无权限修改此文件夹", nil)
		return
	}

	// 4. 检查新名称是否与现有文件夹冲突
	var count int64
	if err := dbx.DB.Model(&sealos_entity.Folder{}).
		Where("uid = ? AND parent_folder_id = ? AND name = ? AND id != ?",
			currentUid, folder.ParentFolderId, req.Name, req.Id).
		Count(&count).Error; err != nil {
		libx.Fail(c, "检查文件夹名称失败", gin.H{"error": err.Error()})
		return
	}
	if count > 0 {
		libx.Fail(c, "该名称的文件夹已存在", nil)
		return
	}

	// 5. 获取旧路径和新路径
	oldPath := getFolderPath(folder)
	oldKey := oldPath + "/"

	// 临时更新名称以计算新路径
	originalName := folder.Name
	folder.Name = req.Name
	newPath := getFolderPath(folder)
	newKey := newPath + "/"
	folder.Name = originalName // 恢复原名

	// 使用事务处理
	tx := dbx.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 6. 更新数据库中的文件夹名称
	if err := tx.Model(&sealos_entity.Folder{}).
		Where("id = ?", req.Id).
		Update("name", req.Name).Error; err != nil {
		tx.Rollback()
		libx.Fail(c, "更新文件夹名称失败", gin.H{"error": err.Error()})
		return
	}

	// 7. 更新对象存储中的文件夹标记（如果有）
	if err := updateFolderInObjectStorage(oldKey, newKey); err != nil {
		tx.Rollback()
		libx.Fail(c, "更新对象存储中的文件夹失败", gin.H{"error": err.Error()})
		return
	}

	// 8. 如果需要更新子文件夹和文件的路径（根据需求决定是否实现）
	// 这部分逻辑较为复杂，需要递归更新所有子项的路径
	// 可以先不实现，或者单独作为一个功能

	tx.Commit()

	libx.Ok(c, "文件夹名称更新成功", gin.H{
		"folder_id":  folder.ID,
		"old_name":   originalName,
		"new_name":   req.Name,
		"folder_key": newKey,
	})
}

func GetSonFoldersHandler(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req sealos_dto.GetSonFoldersReq

	if err = c.ShouldBindQuery(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 3. 业务逻辑
	uid := libx.Uid(c)
	var folders []sealos_entity.Folder
	var parentFolder sealos_entity.Folder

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

// DeleteFolderHandler 删除文件夹（支持递归删除）
func DeleteFolderHandler(c *gin.Context) {
	// 1. 解析请求参数
	var req sealos_dto.DeleteFolderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Fail(c, "无效的请求参数", gin.H{"error": err.Error()})
		return
	}

	// 2. 获取文件夹信息
	folder, err := getFolderById(req.Id)
	if err != nil {
		libx.Fail(c, "获取文件夹信息失败", gin.H{"error": err.Error()})
		return
	}

	// 3. 获取文件夹路径
	folderPath := getFolderPath(folder)
	folderKey := folderPath + "/"

	// 使用事务处理
	tx := dbx.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 4. 递归删除对象存储中的内容
	if err := deleteFolderContentsFromObjectStorage(folderKey); err != nil {
		tx.Rollback()
		libx.Fail(c, "从对象存储删除文件夹内容失败", gin.H{"error": err.Error()})
		return
	}

	// 5. 删除数据库中的文件夹记录
	if err := tx.Delete(&folder).Error; err != nil {
		tx.Rollback()
		libx.Fail(c, "从数据库删除文件夹记录失败", gin.H{"error": err.Error()})
		return
	}

	// 6. 删除所有子文件夹记录（如果有）
	if err := tx.Where("parent_folder_id = ?", req.Id).Delete(&sealos_entity.Folder{}).Error; err != nil {
		tx.Rollback()
		libx.Fail(c, "删除子文件夹记录失败", gin.H{"error": err.Error()})
		return
	}

	// 提交事务
	tx.Commit()

	libx.Ok(c, "文件夹删除成功", nil)
}

// deleteFolderContentsFromObjectStorage 递归删除文件夹内容
func deleteFolderContentsFromObjectStorage(prefix string) error {
	config := &aws.Config{
		Endpoint:         aws.String(Endpoint),
		Region:           aws.String(Region),
		Credentials:      credentials.NewStaticCredentials(AccessKeyID, SecretAccessKey, ""),
		S3ForcePathStyle: aws.Bool(true),
	}

	sess, err := session.NewSession(config)
	if err != nil {
		return err
	}

	svc := s3.New(sess)

	// 列出所有对象
	var objectKeys []*s3.ObjectIdentifier
	err = svc.ListObjectsV2Pages(&s3.ListObjectsV2Input{
		Bucket: aws.String(BucketName),
		Prefix: aws.String(prefix),
	}, func(page *s3.ListObjectsV2Output, lastPage bool) bool {
		for _, obj := range page.Contents {
			objectKeys = append(objectKeys, &s3.ObjectIdentifier{
				Key: obj.Key,
			})
		}
		return !lastPage
	})
	if err != nil {
		return err
	}

	// 批量删除对象
	if len(objectKeys) > 0 {
		_, err = svc.DeleteObjects(&s3.DeleteObjectsInput{
			Bucket: aws.String(BucketName),
			Delete: &s3.Delete{
				Objects: objectKeys,
				Quiet:   aws.Bool(true),
			},
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func updateFolderInObjectStorage(oldKey, newKey string) error {
	// 1. 检查旧文件夹是否存在
	config := &aws.Config{
		Endpoint:         aws.String(Endpoint),
		Region:           aws.String(Region),
		Credentials:      credentials.NewStaticCredentials(AccessKeyID, SecretAccessKey, ""),
		S3ForcePathStyle: aws.Bool(true),
	}

	sess, err := session.NewSession(config)
	if err != nil {
		return err
	}
	svc := s3.New(sess)

	// 2. 检查旧文件夹是否存在
	_, err = svc.HeadObject(&s3.HeadObjectInput{
		Bucket: aws.String(BucketName),
		Key:    aws.String(oldKey),
	})
	if err != nil {
		// 如果旧文件夹不存在，可能不需要更新
		return nil
	}

	// 3. 创建新文件夹标记
	_, err = svc.PutObject(&s3.PutObjectInput{
		Bucket: aws.String(BucketName),
		Key:    aws.String(newKey),
	})
	if err != nil {
		return err
	}

	// 4. 删除旧文件夹标记
	_, err = svc.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(BucketName),
		Key:    aws.String(oldKey),
	})

	return err
}

// 辅助函数
func createFolderInObjectStorage(folderKey string) error {
	config := &aws.Config{
		Endpoint:         aws.String(Endpoint),
		Region:           aws.String(Region),
		Credentials:      credentials.NewStaticCredentials(AccessKeyID, SecretAccessKey, ""),
		S3ForcePathStyle: aws.Bool(true),
	}

	sess, err := session.NewSession(config)
	if err != nil {
		return err
	}

	// 创建一个0字节的对象，以/结尾表示文件夹
	_, err = s3.New(sess).PutObject(&s3.PutObjectInput{
		Bucket: aws.String(BucketName),
		Key:    aws.String(folderKey),
	})

	return err
}

func listFolderContents(prefix string) (*FolderContents, error) {
	config := &aws.Config{
		Endpoint:         aws.String(Endpoint),
		Region:           aws.String(Region),
		Credentials:      credentials.NewStaticCredentials(AccessKeyID, SecretAccessKey, ""),
		S3ForcePathStyle: aws.Bool(true),
	}

	sess, err := session.NewSession(config)
	if err != nil {
		return nil, err
	}

	svc := s3.New(sess)
	resp, err := svc.ListObjectsV2(&s3.ListObjectsV2Input{
		Bucket: aws.String(BucketName),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		return nil, err
	}

	contents := &FolderContents{
		Files: make([]string, 0),
	}

	for _, item := range resp.Contents {
		// 排除文件夹标记对象本身
		if *item.Key == prefix {
			continue
		}
		contents.Files = append(contents.Files, *item.Key)
	}

	return contents, nil
}

func isFolderEmpty(prefix string) (bool, error) {
	contents, err := listFolderContents(prefix)
	if err != nil {
		return false, err
	}
	return len(contents.Files) == 0, nil
}

func deleteFolderFromObjectStorage(folderKey string) error {
	config := &aws.Config{
		Endpoint:         aws.String(Endpoint),
		Region:           aws.String(Region),
		Credentials:      credentials.NewStaticCredentials(AccessKeyID, SecretAccessKey, ""),
		S3ForcePathStyle: aws.Bool(true),
	}

	sess, err := session.NewSession(config)
	if err != nil {
		return err
	}

	_, err = s3.New(sess).DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(BucketName),
		Key:    aws.String(folderKey),
	})

	return err
}

func getFolderById(id uint) (*sealos_entity.Folder, error) {
	var folder sealos_entity.Folder
	if err := dbx.DB.First(&folder, id).Error; err != nil {
		return nil, err
	}
	return &folder, nil
}

func getFolderPath(folder *sealos_entity.Folder) string {
	if folder.ParentFolderId == 0 {
		return folder.Name
	}
	parent, err := getFolderById(folder.ParentFolderId)
	if err != nil {
		return folder.Name
	}
	return getFolderPath(parent) + "/" + folder.Name
}

func getCurrentUserID(c *gin.Context) uint {
	// 实现根据你的认证系统获取当前用户ID的逻辑
	// 示例: return c.GetUint("userID")
	return 0
}

type FolderContents struct {
	Files []string `json:"files"`
}
