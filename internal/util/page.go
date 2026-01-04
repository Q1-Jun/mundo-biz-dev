package util

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// Pagination 分页参数结构体
type Pagination struct {
	Page     int
	PageSize int
	Total    int64
}

// GetPagination 从请求中获取分页参数
func GetPagination(c *gin.Context, defaultPageSize int) Pagination {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", strconv.Itoa(defaultPageSize)))

	// 确保最小值和最大值
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > 100 {
		pageSize = 100
	}

	return Pagination{
		Page:     page,
		PageSize: pageSize,
	}
}

// PaginationResult 分页结果结构体
type PaginationResult struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
}

// Paginate 封装分页结果
func Paginate(data interface{}, total int64, pagination Pagination) PaginationResult {
	totalPages := int(total) / pagination.PageSize
	if int(total)%pagination.PageSize != 0 {
		totalPages++
	}

	return PaginationResult{
		Data:       data,
		Page:       pagination.Page,
		PageSize:   pagination.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}
}
