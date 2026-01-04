package cloud_disk_infra

import (
	"fmt"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_entity"
	"math"
)

// 用关键词搜索
func SearchFile(searchString string, page int, pageSize int) (map[string]any, error) {
	// 计算偏移量
	offset := (page - 1) * pageSize

	var totalFiles int64

	// 在数据库搜索文件
	var err error
	var files []cloud_disk_entity.File
	fmt.Printf("Searching for: %s\n", searchString)
	err = dbx.DB.Where("name LIKE ?", "%"+searchString+"%").
		Offset(offset).Limit(pageSize).
		Find(&files).Error
	if err != nil {
		return nil, err
	}
	// 计算文件的总记录数
	err = dbx.DB.Model(&cloud_disk_entity.File{}).
		Where("name LIKE ?", "%"+searchString+"%").
		Count(&totalFiles).Error
	if err != nil {
		return nil, err
	}

	fmt.Println("totalFiles: ", totalFiles)
	fmt.Println("files: ", files)
	if totalFiles == 0 {
		return map[string]any{
			"files":      nil,
			"totalPages": 0,
		}, nil
	}
	// 计算总页数，注意需要向上取整
	totalPages := int(math.Ceil(float64(totalFiles) / float64(pageSize)))
	// 返回结果
	return map[string]any{
		"files":      files,
		"totalPages": totalPages,
	}, nil
}

func SearchFolder(searchString string, page int, pageSize int) (map[string]interface{}, error) {
	// 计算偏移量
	offset := (page - 1) * pageSize

	var err error
	// 在数据库搜索文件夹
	var folders []cloud_disk_entity.Folder
	err = dbx.DB.Where("name LIKE ?", "%"+searchString+"%").
		Offset(offset).Limit(pageSize).
		Find(&folders).Error
	if err != nil {
		return nil, err
	}

	var totalFolders int64

	// 计算文件的总记录数
	err = dbx.DB.Model(&cloud_disk_entity.File{}).
		Where("name LIKE ?", "%"+searchString+"%").
		Count(&totalFolders).Error
	if err != nil {
		return nil, err
	}

	// 计算总页数，注意需要向上取整
	totalPages := int(math.Ceil(float64(totalFolders) / float64(pageSize)))

	// 返回结果
	return map[string]interface{}{
		"folders":    folders,
		"totalPages": totalPages,
	}, nil
}
