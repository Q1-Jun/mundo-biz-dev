package getfiles_handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/getfiles/getfiles_dto"
	"github.com/yuuki798/TimerMe3/internal/app/getfiles/getfiles_entity"
	"github.com/yuuki798/TimerMe3/internal/app/sealos/sealos_entity"
	"net/http"
)

func GetFiles(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req getfiles_dto.GetFoldersReq

	if err = c.ShouldBindJSON(&req); err != nil {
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
	uid := 7
	var filesNew []sealos_entity.File // 按创建时间排序
	var filesHot []sealos_entity.File // 按热度排序
	var folders []getfiles_entity.Folder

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
	query := dbx.DB.Model(&sealos_entity.File{}).Where("folder_id = ? and uid=?", req.Id, uid)

	// 添加搜索条件
	if req.SearchText != "" {
		query = query.Where("name LIKE ?", "%"+req.SearchText+"%")
	}

	if err := query.Count(&totalCount).Error; err != nil {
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
		"search_text":       req.SearchText,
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
		query := dbx.DB.Where("folder_id = ? and uid=?", req.Id, uid)
		if req.SearchText != "" {
			query = query.Where("name LIKE ?", "%"+req.SearchText+"%")
		}
		if err := query.Order("SUBSTRING(name, 1, 8) DESC").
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
		query := dbx.DB.Where("folder_id = ? and uid=?", req.Id, uid)
		if req.SearchText != "" {
			query = query.Where("name LIKE ?", "%"+req.SearchText+"%")
		}
		if err := query.Order("hotness DESC").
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
		queryNew := dbx.DB.Where("folder_id = ? and uid=?", req.Id, uid)
		queryHot := dbx.DB.Where("folder_id = ? and uid=?", req.Id, uid)

		if req.SearchText != "" {
			queryNew = queryNew.Where("name LIKE ?", "%"+req.SearchText+"%")
			queryHot = queryHot.Where("name LIKE ?", "%"+req.SearchText+"%")
		}

		if err := queryNew.Order("created_at DESC").
			Offset(offset).
			Limit(req.PageSize).
			Find(&filesNew).Error; err != nil {
			libx.Err(c, http.StatusInternalServerError, "获取文件失败", err)
			return
		}

		if err := queryHot.Order("hotness DESC").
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
