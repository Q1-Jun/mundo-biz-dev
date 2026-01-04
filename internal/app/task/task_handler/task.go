package task_handler

import (
	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/task/task_dto"
	"github.com/yuuki798/TimerMe3/internal/app/task/task_entity"
	"log"
	"net/http"
	"strconv"
	"time"
)

func GetTasks(c *gin.Context) {
	var tasks []task_entity.Task
	uid := libx.Uid(c)
	// 返回切片
	err := dbx.DB.Preload("CheckIn").Where("uid=?", uid).Find(&tasks).Error
	if err != nil {
		libx.Err(c, 500, "获取任务表失败", err)
		return
	}
	libx.Ok(c, "获取任务表成功", gin.H{
		"tasks": tasks,
	})
}

func CreateTask(c *gin.Context) {
	var req task_dto.AddTaskReq
	var task task_entity.Task

	uid := libx.Uid(c)
	// json->struct
	err := c.ShouldBindJSON(&req)
	if err != nil {
		libx.Err(c, 400, "json req 绑定错误", err)
		return
	}
	if req.Type == 1 {
		task.TotalTime = req.TotalTime
	} else if req.Type == 2 {
		task.Duration = req.Duration
	}
	task.Name = req.Name
	task.Duration = req.Duration
	task.StartTime = time.Now()
	task.EndTime = task.StartTime.Add(time.Duration(task.Duration) * time.Minute)
	task.Status = "paused"
	task.Uid = uid
	task.Type = req.Type
	task.CheckStatus = "private"

	// struct->dbx.DB
	err = dbx.DB.Create(&task).Error
	if err != nil {
		libx.Err(c, 500, "创建任务失败", err)
	}
	libx.Ok(c, "创建"+task.Name+"任务成功", gin.H{
		"task": task,
	})
}

func UpdateTask(c *gin.Context) {
	var task task_entity.Task
	var req task_dto.UpdateTaskReq

	uid := libx.Uid(c)
	err := c.ShouldBindJSON(&req)
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "json req 绑定错误", err)
		return
	}
	if req.Recover {
		err = dbx.DB.Unscoped().Where("id=? and uid=?", c.Param("id"), uid).First(&task).Error
		if err != nil {
			libx.Err(c, http.StatusNotFound, "record not found", err)
			return
		}
	} else {
		err = dbx.DB.Where("id=? and uid=?", c.Param("id"), uid).First(&task).Error
		if err != nil {
			libx.Err(c, http.StatusNotFound, "record not found", err)
			return
		}
	}

	if req.Name != "" {
		task.Name = req.Name
	}
	if req.Duration != 0 {
		task.Duration = req.Duration
	}
	if req.Type != task.Type {
		task.Type = req.Type
	}
	if req.TotalTime != 0 {
		task.TotalTime = req.TotalTime
	}
	if req.Recover {
		dbx.DB.Unscoped().Where("uid=?", uid).Model(&task).Update("deleted_at", nil)
	}
	dbx.DB.Save(&task)
	libx.Ok(c, "更新任务成功", gin.H{
		"task": task,
	})
}

func DeleteTask(c *gin.Context) {
	var task task_entity.Task

	uid := libx.Uid(c)
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "id必须为数字", err)
		return
	}
	if id == 0 {
		libx.Err(c, http.StatusBadRequest, "id不能为空", nil)
		return
	}
	err = dbx.DB.Where("id=? and uid=?", id, uid).Find(&task).Error
	if err != nil {
		libx.Err(c, http.StatusNotFound, "未找到记录", err)
		return
	}

	if task.Type == 2 {
		task.CancelCheckIn()
	}
	dbx.DB.Delete(&task)

	libx.Ok(c, "删除任务成功", nil)
}

func StartTask(c *gin.Context) {
	var task task_entity.Task

	uid := libx.Uid(c)
	taskID := c.Param("id")
	err := dbx.DB.Where("id = ? and uid=?", taskID, uid).First(&task).Error
	if err != nil {
		libx.Err(c, 404, "任务未找到", err)
		return
	}
	if task.Status == "running" {
		libx.Err(c, 400, "任务已经开始！", nil)
		return
	}
	if task.Type == 2 {
		task.Cron = cron.New()
		_, err = task.Cron.AddFunc("0 23 * * *", func() {
			now := time.Now()
			if now.After(task.StartTime) && now.Before(task.EndTime) {
				var checkIn task_entity.CheckIn
				today := now.Format("2006-01-02")
				err = dbx.DB.Where("uid = ? AND task_id = ? AND DATE(check_in_at) = ?", task.Uid, task.ID, today).First(&checkIn).Error
				if err != nil {
					// User has not checked in today, record a missed check-in
					checkIn = task_entity.CheckIn{
						Uid:       task.Uid,
						TaskID:    uint(uint64(task.ID)),
						Status:    "missed",
						CheckInAt: now,
					}
					err = dbx.DB.Create(&checkIn).Error
					if err != nil {
						log.Println("Failed to create check-in record", err)
					} else {
						task.CheckIn = append(task.CheckIn, checkIn)
						log.Println("Created missed check-in record")
					}
				}
			}
		})
		if err != nil {
			libx.Err(c, 500, "cron任务添加失败", err)
			return
		}
		task.Cron.Start()
	}
	task.Status = "running"
	dbx.DB.Save(&task)
	libx.Ok(c, "任务开始", gin.H{
		"task": task,
	})
}

func PauseTask(c *gin.Context) {
	var task task_entity.Task

	uid := libx.Uid(c)
	err := dbx.DB.Where("id=? and uid=?", c.Param("id"), uid).First(&task).Error
	if err != nil {
		libx.Err(c, 404, "未找到任务", err)
		return
	}
	if task.Status != "running" {
		libx.Err(c, 400001, "任务未开始", nil)
		return
	}
	elapsedTime := int(time.Since(task.StartTime).Seconds())
	if task.Type == 1 {
		task.Duration -= elapsedTime
	}
	task.Status = "paused"
	dbx.DB.Save(&task)
	libx.Ok(c, "任务暂停", gin.H{
		"task": task,
	})
}

func CompleteTask(c *gin.Context) {
	var task task_entity.Task

	uid := libx.Uid(c)
	err := dbx.DB.Where("id=? and uid=?", c.Param("id"), uid).First(&task).Error
	if err != nil {
		libx.Err(c, 404, "record not found", err)
		return
	}
	task.Status = "completed"
	if task.Type == 2 {
		task.CancelCheckIn()
	}
	dbx.DB.Save(&task)
	libx.Ok(c, "Task completed", gin.H{
		"task": task,
	})
}

func ResetTask(c *gin.Context) { // 新增reset_task函数
	var task task_entity.Task

	uid := libx.Uid(c)
	err := dbx.DB.Where("id=? and uid=?", c.Param("id"), uid).First(&task).Error
	if err != nil {
		libx.Ok(c, "record not found", nil)
		return
	}
	task.Duration = 0
	task.Status = "paused"
	dbx.DB.Save(&task)
	libx.Ok(c, "Task reset", gin.H{
		"task": task,
	})
}

func CheckIn(c *gin.Context) {
	var checkIn task_entity.CheckIn
	uid := libx.Uid(c)
	taskID := c.Param("id")

	today := time.Now().Format("2006-01-02")
	err := dbx.DB.Where("uid = ? AND task_id = ? AND DATE(check_in_at) = ?", uid, taskID, today).First(&checkIn).Error
	if err == nil {
		libx.Err(c, http.StatusBadRequest, "今天已经打卡", nil)
		return
	}

	checkIn.Uid = uid
	TaskID, _ := strconv.ParseUint(taskID, 10, 64)
	checkIn.TaskID = uint(TaskID)
	checkIn.CheckInAt = time.Now()
	checkIn.Status = "completed"

	err = dbx.DB.Create(&checkIn).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "打卡失败", err)
		return
	}

	var task task_entity.Task
	err = dbx.DB.Where("id = ? and uid = ?", taskID, uid).First(&task).Error
	if err == nil {
		task.CheckIn = append(task.CheckIn, checkIn)
		dbx.DB.Save(&task)
	}

	libx.Ok(c, "打卡成功", gin.H{
		"check_in": checkIn,
	})
}

func GetCheckIns(c *gin.Context) {
	var checkIns []task_entity.CheckIn
	uid := libx.Uid(c)

	err := dbx.DB.Where("uid = ?", uid).Find(&checkIns).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取打卡记录失败", err)
		return
	}

	libx.Ok(c, "获取打卡记录成功", gin.H{
		"check_ins": checkIns,
	})
}

func ChangeTaskStatus(c *gin.Context) {
	uid := libx.Uid(c)
	var req *task_dto.TaskListReq
	var tasks []task_entity.Task
	err := c.ShouldBindJSON(&req)
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "json req 绑定错误", err)
		return
	}
	for _, id := range req.ID {
		var task task_entity.Task
		err = dbx.DB.Where("id = ? and uid = ?", id, uid).First(&task).Error
		if err != nil {
			libx.Err(c, http.StatusNotFound, "record not found", err)
			return
		}
		if task.CheckStatus == "public" {
			task.CheckStatus = "private"
		} else {
			task.CheckStatus = "public"
		}
		err = dbx.DB.Save(&task).Error
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, "更新失败", err)
			return
		}
		tasks = append(tasks, task)
	}
	libx.Ok(c, "更新成功", gin.H{
		"tasks": tasks,
	})
}

func GetPublicTasks(c *gin.Context) {
	var req *task_dto.TaskListReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "json req 绑定错误", err)
		return
	}
	var tasks []task_entity.Task
	for _, id := range req.ID {
		var task task_entity.Task
		err = dbx.DB.Preload("CheckIn").Where("id = ? and check_status = ?", id, "public").Find(&task).Error
		if err != nil {
			libx.Err(c, http.StatusNotFound, "record not found", err)
			return
		}
		if task.CheckStatus == "public" {
			tasks = append(tasks, task)
		}
	}

	libx.Ok(c, "获取成功", gin.H{
		"tasks": tasks,
	})
}
