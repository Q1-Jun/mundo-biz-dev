package download_handler

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/core/limit"
	"github.com/yuuki798/TimerMe3/core/miniox"
	"github.com/yuuki798/TimerMe3/internal/app/cloud_disk/cloud_disk_infra"
	"github.com/yuuki798/TimerMe3/internal/app/download/download_dto"
	"github.com/yuuki798/TimerMe3/internal/app/download/download_entity"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

var globalRateLimiter *limit.RateLimiter

func LimitInit() {
	// 初始化全局限流器，例如，最大下载任务数为20
	globalRateLimiter = limit.NewRateLimiter(20)
}

var (
	userRequestCounter map[string]int64
	maxRequestsPerUser int64 = 100
	lastResetDate      string
	mu                 sync.Mutex // 添加互斥锁来保护共享资源
)

func RequestInit() {
	userRequestCounter = make(map[string]int64)
	lastResetDate = time.Now().Format("2006-01-02") // 初始化为当前日期
	resetUserRequestCounterDaily()                  // 调用函数来启动定时任务
}

func resetUserRequestCounterDaily() {
	go func() {
		for {
			now := time.Now()
			// 每天午夜重置请求计数器
			nextDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, 1)
			time.Sleep(nextDay.Sub(now))

			mu.Lock()                                       // 加锁
			userRequestCounter = make(map[string]int64)     // 重置请求计数器
			lastResetDate = time.Now().Format("2006-01-02") // 更新最后重置日期
			mu.Unlock()                                     // 解锁
		}
	}()
}

func DownloadFiles(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req download_dto.DownloadFilesReq
	if err = c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if len(req.Name) == 0 {
		libx.Err(c, http.StatusBadRequest, "文件名列表不能为空", nil)
		return
	}

	// 3. 业务逻辑
	// 声明一个变量来存储消息
	var url string
	var name string
	name = req.Name
	// 生成一个唯一的任务ID
	taskID := uuid.New().String()

	// 尝试添加任务到下载队列
	globalRateLimiter.TryAddTask(taskID)

	// 检查任务是否被添加到下载队列

	if atomic.LoadInt32(&globalRateLimiter.DownloadingCount) < globalRateLimiter.MaxDownloading {
		// 任务已添加到下载队列，继续执行下载
		uid := libx.Uid(c)

		// 在检查用户请求次数之前，确保计数器已根据日期重置
		currentDay := time.Now().Format("2006-01-02")
		if currentDay != lastResetDate {
			mu.Lock()
			userRequestCounter = make(map[string]int64) // 重置请求计数器
			lastResetDate = currentDay                  // 更新最后重置日期
			mu.Unlock()
		}
		// 检查用户请求次数
		if count, exists := userRequestCounter[strconv.Itoa(int(uid))]; exists && count >= maxRequestsPerUser {
			libx.Ok(c, "今日请求次数超过限制", nil)
			return
		}

		// 根据文件名、文件夹ID查询数据库获取文件信息
		var newfile download_entity.File
		affected := dbx.DB.Where("name = ? and folder_id = ? ", name, req.FolderId).First(&newfile).RowsAffected
		if affected == 0 {
			libx.Err(c, http.StatusBadRequest, fmt.Sprintf("文件 %s 不存在", name), nil)
			return
			globalRateLimiter.RemoveTaskFromDownloadingQueue(taskID) // 移除任务 			// 跳过当前文件，继续处理下一个文件
		}

		// 获取用户名来构建MinIO文件路径
		//username := libx.GetUsername(c)
		username := "九思"
		objectName := username + cloud_disk_infra.GetPathWithId(uint(req.FolderId)) + "/" + name

		// 使用GetDownloadURL函数来处理文件下载
		downloadURL, err := miniox.GetDownloadURL(c, "timerme", objectName, name)
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, fmt.Sprintf("获取文件 %s 下载URL失败", name), err)
			return
			globalRateLimiter.RemoveTaskFromDownloadingQueue(taskID)
		}

		// 更新文件的hotness值
		if err := dbx.DB.Model(&newfile).Update("hotness", newfile.Hotness+1).Error; err != nil {
			libx.Err(c, http.StatusInternalServerError, fmt.Sprintf("更新文件 %s hotness失败", name), err)
			return
			globalRateLimiter.RemoveTaskFromDownloadingQueue(taskID)
		}
		url = downloadURL

		// 下载完成后，从下载队列中移除任务
		globalRateLimiter.RemoveTaskFromDownloadingQueue(taskID)
		userRequestCounter[strconv.Itoa(int(uid))]++
	} else {
		// 下载队列已满，返回等待信息
		libx.Ok(c, "下载任务已排队，请稍候", nil)
		return
	}

	// 返回所有文件的下载URL和消息
	libx.Ok(c, "下载结果", gin.H{"url": url})
}
