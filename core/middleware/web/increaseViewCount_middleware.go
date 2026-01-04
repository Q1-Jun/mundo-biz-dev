package web

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/model"
	"gorm.io/gorm"
	"net/http"
	"strconv"
	"time"
)

// 记录用户每天浏览量的中间件
func IncreaseViewCount() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取 QuestionPostID
		QuestionPostID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			libx.Err(c, http.StatusBadRequest, "帖子的编号必须是数字", err)
			c.Abort()
			return
		}

		// 获取当前用户ID
		uid := libx.Uid(c)

		// 查找帖子
		var QuestionPost model.QuestionPost
		err = dbx.DB.Where("id=?", QuestionPostID).First(&QuestionPost).Error
		if err != nil {
			libx.Err(c, http.StatusNotFound, "未找到符合条件的帖子", err)
			c.Abort()
			return
		}

		// 检查用户今天是否已经浏览过该帖子
		var viewRecord model.ViewRecord
		today := time.Now().Truncate(24 * time.Hour)
		err = dbx.DB.Where("user_id=? AND post_id=? AND created_at >= ?", uid, QuestionPostID, today).First(&viewRecord).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			libx.Err(c, http.StatusInternalServerError, "检查浏览记录失败", err)
			c.Abort()
			return
		}

		// 如果用户今天没有浏览过该帖子，则增加浏览量并记录浏览行为
		if err == gorm.ErrRecordNotFound {
			QuestionPost.View += 1
			err = dbx.DB.Save(&QuestionPost).Error
			if err != nil {
				libx.Err(c, http.StatusInternalServerError, "更新帖子浏览量失败", err)
				c.Abort()
				return
			}

			// 记录浏览行为
			viewRecord = model.ViewRecord{
				UserID: uid,
				PostID: uint(QuestionPostID),
			}
			err = dbx.DB.Create(&viewRecord).Error
			if err != nil {
				libx.Err(c, http.StatusInternalServerError, "记录浏览行为失败", err)
				c.Abort()
				return
			}
		}
		// 继续处理请求
		c.Next()
	}
}
