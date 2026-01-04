package cloud_disk_handler

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/esx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_dto"
	"net/http"
)

func SearchFolderAndFile(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req cloud_disk_dto.SearchFolderAndFileReq
	if err = c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.Keyword == "" {
		libx.Err(c, http.StatusBadRequest, "关键字不能为空", nil)
		return
	}

	if req.Type == "" {
		libx.Err(c, http.StatusBadRequest, "类型不能为空", nil)
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}
	// 3. 业务逻辑
	documents, err := esx.SearchDocuments(req.Type, req.Keyword)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "搜索失败", err)
		return
	}
	fmt.Printf("Type of documents: %T\n", documents)

	libx.Ok(c, "搜索成功", gin.H{
		"documents": documents,
	})
}
