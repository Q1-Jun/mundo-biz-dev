package cloud_disk_handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_dto"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_entity"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_infra"
	"net/http"
)

func SearchFile(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req cloud_disk_dto.SearchFileOrFolderReq
	if err = c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.Keyword == "" {
		libx.Err(c, http.StatusBadRequest, "关键字不能为空", nil)
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}

	// 默认十页
	if req.PageSize == 0 {
		req.PageSize = 10
	}
	// 3. 业务逻辑
	maps, err := cloud_disk_infra.SearchFile(req.Keyword, req.Page, req.PageSize)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "搜索失败", err)
		return
	}

	files, ok := maps["files"].([]cloud_disk_entity.File)
	if !ok {
		libx.Err(c, http.StatusInternalServerError, "类型转换错误", nil)
		return
	}

	totalPages, ok := maps["totalPages"].(int)
	if !ok {
		libx.Err(c, http.StatusInternalServerError, "类型转换错误", nil)
		return
	}

	libx.Ok(c, "搜索成功", gin.H{
		"files":      files,
		"totalPages": totalPages,
	})
}

func SearchFolder(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req cloud_disk_dto.SearchFileOrFolderReq
	if err = c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.Keyword == "" {
		libx.Err(c, http.StatusBadRequest, "关键字不能为空", nil)
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}

	// 默认十页
	if req.PageSize == 0 {
		req.PageSize = 10
	}
	// 3. 业务逻辑
	maps, err := cloud_disk_infra.SearchFolder(req.Keyword, req.Page, req.PageSize)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "搜索失败", err)
		return
	}

	folders, ok := maps["folders"].([]cloud_disk_entity.Folder)
	if !ok {
		libx.Err(c, http.StatusInternalServerError, "类型转换错误", nil)
		return
	}

	totalPages, ok := maps["totalPages"].(int)
	if !ok {
		libx.Err(c, http.StatusInternalServerError, "类型转换错误", nil)
		return
	}

	libx.Ok(c, "搜索成功", gin.H{
		"folders":    folders,
		"totalPages": totalPages,
	})
}
