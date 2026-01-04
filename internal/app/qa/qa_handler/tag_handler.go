package qa_handler

import (
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/goccy/go-json"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"io"
	"net/http"
	"reflect"
	"strings"
)

func validateTags(tags *[]string) error {
	// 输出初始 tags 数组
	fmt.Println("Initial tags:", *tags)

	for _, tag := range *tags {
		if tag == "" {
			continue // 跳过空标签
		}

		var existingTag model.Tag
		// 查询标签表，检查标签是否已存在
		err := dbx.DB.Where("name = ?", tag).First(&existingTag).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// 标签不存在
				return fmt.Errorf("标签 %s 不存在", tag)
			}
			// 其他数据库错误
			return fmt.Errorf("数据库查询错误: %v", err)
		}
	}

	// 删除空标签
	for i := 0; i < len(*tags); i++ {
		if (*tags)[i] == "" {
			// 删除空标签
			*tags = append((*tags)[:i], (*tags)[i+1:]...)
			i-- // 调整索引，防止跳过下一个元素
		}
	}

	// 输出删除空标签后的 tags 数组
	fmt.Println("Filtered tags:", *tags)

	// 如果删除后 tags 数组为空，返回错误
	if len(*tags) == 0 {
		return fmt.Errorf("标签不能为空")
	}

	// 如果有有效标签，则返回 nil
	return nil
}

// 创建标签
func CreateTag(c *gin.Context) {
	var tag model.Tag
	err := c.ShouldBindJSON(&tag)
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "json 请求绑定错误", err)
		return
	}

	// 检查标签名称
	var existingTag model.Tag
	err = dbx.DB.Where("name = ?", tag.Name).First(&existingTag).Error

	if err == nil {
		libx.Err(c, http.StatusConflict, "标签名称已存在", nil)
		return
	} else if err != gorm.ErrRecordNotFound {
		libx.Err(c, http.StatusInternalServerError, "数据库查询错误", err)
		return
	}

	err = dbx.DB.Create(&tag).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "标签已经存在", err)
		return
	}

	libx.Ok(c, "创建标签成功", gin.H{
		"tag": tag,
	})
}

// 删除标签
func DeleteTag(c *gin.Context) {
	tagID := c.Param("id")

	// 查找标签
	var tag model.Tag
	err := dbx.DB.Where("id = ?", tagID).First(&tag).Error
	if err != nil {
		libx.Err(c, http.StatusNotFound, "未找到标签", err)
		return
	}

	err = dbx.DB.Delete(&tag).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "删除标签失败", err)
		return
	}

	libx.Ok(c, "删除标签成功", nil)
}

// 更新标签
func UpdateTag(c *gin.Context) {
	tagID := c.Param("id")

	// 查找现有标签
	var tag model.Tag
	err := dbx.DB.Unscoped().Where("id = ?", tagID).First(&tag).Error
	if err != nil {
		libx.Err(c, http.StatusNotFound, "未找到标签", err)
		return
	}
	var updateTag model.Tag
	err = c.ShouldBindJSON(&updateTag)
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "JSON 绑定错误", err)
		return
	}

	// 如果标签已经被标记为删除，清空 deleted_at
	if !tag.DeletedAt.Time.IsZero() {
		tag.DeletedAt.Valid = false
	}

	// 处理更新的名称
	if updateTag.Name == "" || updateTag.Name == tag.Name {
		// 名称为空或与当前名称相同，直接更新分类和描述
		if updateTag.Category != "" {
			tag.Category = updateTag.Category
		}
		if updateTag.Description != "" {
			tag.Description = updateTag.Description
		}
	} else {
		// 新名称情况，检查是否已存在
		existingTag := model.Tag{}
		err = dbx.DB.Where("name = ?", updateTag.Name).First(&existingTag).Error
		if err == nil {
			libx.Err(c, http.StatusConflict, "标签名称已被使用", nil)
			return
		}

		// 更新名称
		tag.Name = updateTag.Name
		tag.Category = updateTag.Category
		tag.Description = updateTag.Description
	}

	// 保存更新后的标签
	err = dbx.DB.Save(&tag).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "更新标签失败", err)
		return
	}

	libx.Ok(c, "更新标签成功", gin.H{"tag": tag})
}

// 获取标签列表
func GetTags(c *gin.Context) {

	var tags []model.Tag
	err := dbx.DB.Find(&tags).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取标签列表失败", err)
		return
	}

	libx.Ok(c, "获取标签列表成功", gin.H{
		"tags": tags,
	})
}

func handleFileUpload(c *gin.Context) ([]string, error) {
	var pictureData []string

	// 获取表单数据
	form, err := c.MultipartForm()
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "获取表单数据失败", err)
		return nil, err
	}

	files := form.File["picture"]
	for _, file := range files {
		// 打开文件
		fileData, err := file.Open()
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, "无法打开文件", err)
			return nil, err
		}
		defer fileData.Close()

		// 读取文件内容并转换成字节数组
		data, err := io.ReadAll(fileData)
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, "读取文件失败", err)
			return nil, err
		}

		// 将图片的二进制数据编码为 Base64 字符串
		encodedData := base64.StdEncoding.EncodeToString(data)

		// 将 Base64 编码后的数据添加到数组中
		pictureData = append(pictureData, encodedData)
	}

	return pictureData, nil
}

// 判断是否需要更新
func checkForUpdates(QuestionPost model.QuestionPost, title, content string, tags []string, pictureData []string) bool {
	hasUpdates := false

	// 判断标题是否有更新
	if title != "" && title != QuestionPost.Title {
		hasUpdates = true
	}

	// 判断内容是否有更新
	if content != "" && content != QuestionPost.Content {
		hasUpdates = true
	}

	// 判断标签是否有更新
	if len(tags) > 0 && IsValidTags(tags) && !areTagsEqual(tags, QuestionPost.Tags) {
		hasUpdates = true
	}

	// 判断图片是否有更新
	if len(pictureData) > 0 && !arePicturesEqual(pictureData, QuestionPost.Picture) {
		hasUpdates = true
	}

	return hasUpdates
}

func arePicturesEqual(newPictures []string, oldPictures datatypes.JSON) bool {
	// 将旧图片的数据从 JSON 格式解析为 Base64 编码的字符串数组
	var oldPicturesData []string
	if err := json.Unmarshal([]byte(oldPictures), &oldPicturesData); err != nil {
		return false
	}

	// 如果新旧图片数量不同，认为有更新
	if len(newPictures) != len(oldPicturesData) {
		return false
	}

	// 比较每一张图片的 Base64 编码数据是否相同
	for i, oldPictureBase64 := range oldPicturesData {
		// 比较新的图片和旧的图片的 Base64 编码是否相同
		if newPictures[i] != oldPictureBase64 {
			return false
		}
	}

	return true
}

func updatePost(c *gin.Context, QuestionPost *model.QuestionPost, title, content string, tags []string, pictureData []string) {
	// 更新标题
	if title != "" {
		QuestionPost.Title = title
	}
	// 更新内容
	if content != "" {
		QuestionPost.Content = content
	}
	// 更新标签（只有在 tags 非空且有效时更新）
	if len(tags) > 0 && IsValidTags(tags) {
		tagsJSON, err := json.Marshal(tags)
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, "标签转换失败", err)
			return
		}
		QuestionPost.Tags = datatypes.JSON(tagsJSON)
	} else {
		// 如果 tags 无效，则保持原标签不变
		fmt.Println("No valid tags provided, keeping existing tags.")
	}
	// 更新图片
	if len(pictureData) > 0 {
		// 将图片的 Base64 编码字符串存储在 Picture 字段中
		pictureJSON, err := json.Marshal(pictureData)
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, "图片路径转换失败", err)
			return
		}
		QuestionPost.Picture = datatypes.JSON(pictureJSON)
	}

	// 保存更新后的帖子
	if err := dbx.DB.Save(QuestionPost).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "更新帖子失败", err)
		return
	}

	libx.Ok(c, "更新请求已提交，等待审核通过", gin.H{
		"QuestionPost": QuestionPost,
	})
}

func submitUpdateRequest(c *gin.Context, QuestionPostID int, title, content string, tags []string, pictureData []string) {
	// 如果标签为空，去除
	if len(tags) == 0 || (len(tags) == 1 && tags[0] == "") {
		tags = nil
	}

	// 创建待审核更新请求
	updateRequest := model.QuestionPostUpdateRequest{
		PostID:  uint(QuestionPostID),
		Title:   title,
		Content: content,
		Tags:    datatypes.JSON([]byte("[" + strings.Join(tags, ",") + "]")), // 转换标签为 JSON 格式
		Status:  "pending",                                                   // 初始状态是待审核
	}

	// 如果有图片，加入图片的 Base64 编码数据
	if len(pictureData) > 0 {
		// 将图片数据转换为 JSON 格式并存储
		pictureJSON, err := json.Marshal(pictureData) // 直接将 Base64 字符串数组转换为 JSON 格式
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, "图片转换失败", err)
			return
		}
		updateRequest.Picture = datatypes.JSON(pictureJSON) // 存储为 JSON 格式的 Base64 编码字符串数组
	}

	// 保存待审核更新请求
	if err := dbx.DB.Create(&updateRequest).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "保存待审核更新请求失败", err)
		return
	}

	libx.Ok(c, "更新请求已提交，等待管理员审核", gin.H{
		"PostID":        QuestionPostID,
		"UpdateRequest": updateRequest,
	})
}

func areTagsEqual(newTags []string, existingTags datatypes.JSON) bool {
	var existingTagsArr []string
	if err := json.Unmarshal([]byte(existingTags), &existingTagsArr); err != nil {
		// 打印错误和数据，调试
		fmt.Println("JSON unmarshalling failed for tags:", err)
		fmt.Println("Existing tags data:", string(existingTags))
		return false
	}
	return reflect.DeepEqual(newTags, existingTagsArr)
}

func IsValidTags(tags []string) bool {
	// 遍历 tags 数组，检查是否有有效标签（非空、非空格的标签）
	for _, tag := range tags {
		if strings.TrimSpace(tag) != "" { // 去掉空格后不为空
			return true
		}
	}
	return false
}
