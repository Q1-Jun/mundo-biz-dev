package anonymity_handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/core/miniox"
	"github.com/yuuki798/TimerMe3/internal/app/anonymity/anonymity_dto"
	"github.com/yuuki798/TimerMe3/internal/app/anonymity/anonymity_entity"
	"net/http"
)

func AddFileAnonymously(c *gin.Context) {
	// 处理文件请求
	var req anonymity_dto.AnonymityRequest
	if err := c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 获取上传的文件
	fileHeader := req.File
	file, err := fileHeader.Open()
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "无法打开文件", err)
		return
	}
	defer file.Close()

	// 查重 + 保存文件信息
	var newFile anonymity_entity.Anonymity
	affected := dbx.DB.Where("name = ? AND size = ?", fileHeader.Filename, fileHeader.Size).First(&newFile).RowsAffected
	if affected > 0 {
		libx.Err(c, http.StatusBadRequest, "该文件已存在，请勿重复发送", nil)
		return
	}

	// 保存文件信息到数据库
	newFile.Name = fileHeader.Filename
	newFile.Size = fileHeader.Size
	newFile.MineType = fileHeader.Header.Get("Content-Type")
	filePath := "anonymous/" + newFile.Name
	newFile.URL = filePath

	err = dbx.DB.Create(&newFile).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "保存文件失败", err)
		return
	}

	// 调用 MinIO 上传文件
	err = miniox.AddFile("timerme", filePath, file, fileHeader.Size, newFile.MineType)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "文件上传到 OSS 失败", err)
		return
	}
	// 返回成功响应
	libx.Ok(c, "文件上传成功")
}
