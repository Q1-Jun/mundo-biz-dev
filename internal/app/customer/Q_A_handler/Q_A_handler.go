package Q_A_handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/customer/Q_A_dto"
	"github.com/yuuki798/TimerMe3/internal/app/customer/Q_A_entity"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_entity"
)

// 常见问题(FAQ)CRUD

func ReadFAQ(c *gin.Context) {
	var question []Q_A_entity.FAQ
	var n int64

	err := dbx.DB.Table("faqs").Where("id!=?", -1).Find(&question).Count(&n).Error
	if err != nil {
		libx.Err(c, 500, "读取数据失败", err)
		return
	}
	if n == 0 {
		libx.Ok(c, "读取成功", gin.H{
			"message": "无常见问题",
		})
	}
	var message Q_A_dto.Message
	var QandA Q_A_dto.QandA
	for _, information := range question {
		QandA.Question = information.Question
		QandA.Answers = information.Answer
		message.Content = append(message.Content, QandA)
	}
	libx.Ok(c, "读取成功", gin.H{
		"message": message,
	})
}

func CreateFAQ(c *gin.Context) {
	uid := libx.Uid(c)
	var q_a Q_A_dto.Q_A
	err := c.ShouldBindJSON(&q_a)
	if err != nil {
		libx.Err(c, 400, "json q_a 绑定错误", err)
		return
	}
	var n int64
	var t Q_A_entity.Feedback
	err = dbx.DB.Table("faqs").Where("question=?", q_a.Question).Find(&t).Count(&n).Error
	if err != nil {
		libx.Err(c, 500, "查找失败", err)
		return
	}
	if n != 0 {
		libx.Err(c, 400, "问题已存在", err)
		return
	}
	newq_a := Q_A_entity.FAQ{
		Uid:      uid,
		Question: q_a.Question,
		Answer:   q_a.Answer,
	}
	err = dbx.DB.Create(&newq_a).Error
	if err != nil {
		libx.Err(c, 500, "创建失败", err)
		return
	}
	libx.Ok(c, "创建成功", gin.H{
		"question": q_a.Question,
		"answer":   q_a.Answer,
	})
}

func UpdateFAQ(c *gin.Context) {
	var q_a Q_A_dto.Update
	err := c.ShouldBindJSON(&q_a)
	if err != nil {
		libx.Err(c, 400, "json q_a 绑定错误", err)
		return
	}
	var Q_a Q_A_entity.FAQ
	var n int64
	err = dbx.DB.Table("faqs").Where("question=?", q_a.Question).Find(&Q_a).Count(&n).Error
	if err != nil {
		libx.Err(c, 500, "查找出错", err)
		return
	}
	if n == 0 {
		libx.Err(c, 400, "问题不存在", err)
		return
	}
	var t Q_A_entity.FAQ
	err = dbx.DB.Table("faqs").Where("question=?", q_a.NewQuestion).Find(&t).Count(&n).Error
	if err != nil {
		libx.Err(c, 500, "查找出错", err)
		return
	}
	//if n != 0 {
	//	libx.Err(c, 400, "问题已存在", err)
	//	return
	//}
	err = dbx.DB.Model(&Q_a).Updates(map[string]interface{}{
		"Question": q_a.NewQuestion,
		"Answer":   q_a.NewAnswer,
	}).Error
	if err != nil {
		libx.Err(c, 500, "更新失败", err)
		return
	}
	libx.Ok(c, "更新成功", gin.H{
		"Question": Q_a.Question,
		"Answer":   Q_a.Answer,
		"id":       Q_a.ID,
	})
}

func DelectFAQ(c *gin.Context) {
	var q_a Q_A_dto.Q_A
	err := c.ShouldBindJSON(&q_a)
	if err != nil {
		libx.Err(c, 400, "json q_a 绑定错误", err)
		return
	}
	var n int64
	var Q_a Q_A_entity.FAQ
	err = dbx.DB.Table("faqs").Where("question=?", q_a.Question).Find(&Q_a).Count(&n).Error
	if err != nil {
		libx.Err(c, 500, "查找出错", err) //?
		return
	}
	if n == 0 {
		libx.Err(c, 400, "问题不存在", err)
		return
	}
	err = dbx.DB.Delete(&Q_a).Error
	if err != nil {
		libx.Err(c, 500, "删除失败", err)
		return
	}
	libx.Ok(c, "删除成功", gin.H{
		"question": q_a.Question,
		"Answer":   q_a.Answer,
	})
}

// 反馈(feedback)CRUD
// 用户查看反馈
func UserRead(c *gin.Context) {
	uid := libx.Uid(c)
	var n int64
	var feedback []Q_A_entity.Feedback
	err := dbx.DB.Table("feedbacks").Where("uid=?", uid).Find(&feedback).Count(&n).Error
	if err != nil {
		libx.Err(c, 500, "读取数据失败", err)
	}
	if n == 0 {
		libx.Ok(c, "读取成功", gin.H{
			"message": "无问题反馈",
		})
	}
	var message Q_A_dto.Message
	var QandA Q_A_dto.QandA
	for _, information := range feedback {
		QandA.Question = information.Question
		QandA.Answers = information.Answer
		message.Content = append(message.Content, QandA)
	}
	libx.Ok(c, "读取成功", gin.H{
		"message": message,
	})
}

// 客服查看反馈
func AdmissionRead(c *gin.Context) {
	var feedback []Q_A_entity.Feedback
	var n int64
	err := dbx.DB.Table("feedbacks").Where("id!=?", -1).Find(&feedback).Count(&n).Error //?
	if err != nil {
		libx.Err(c, 500, "读取数据失败", err)
		return
	}
	if n == 0 {
		libx.Ok(c, "读取成功", gin.H{
			"message": "无问题反馈",
		})
	}
	var message Q_A_dto.Message
	var QandA Q_A_dto.QandA
	for _, information := range feedback {
		QandA.Question = information.Question
		QandA.Answers = information.Answer
		message.Content = append(message.Content, QandA)
	}
	libx.Ok(c, "读取成功", gin.H{
		"message": message,
	})
}

func CreatFeedback(c *gin.Context) {
	var feedback Q_A_dto.Send
	err := c.ShouldBindJSON(&feedback)
	if err != nil {
		libx.Err(c, 400, "json q_a 绑定错误", err)
		return
	}
	uid := libx.Uid(c)
	var user user_entity.MundoUser
	err = dbx.DB.Table("mundo_users").Where("id=?", uid).Find(&user).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	var n int64
	var t Q_A_entity.Feedback
	err = dbx.DB.Table("feedbacks").Where("question=? and uid=?", feedback.Question, uid).Find(&t).Count(&n).Error
	if err != nil {
		libx.Err(c, 500, "查找失败", err)
		return
	}
	if n != 0 {
		libx.Err(c, 400, "问题已存在", err)
		return
	}
	newfeedback := Q_A_entity.Feedback{
		Uid:      uid,
		Question: feedback.Question,
		//Answer:     "",
		//Respondent: "",
	}
	err = dbx.DB.Create(&newfeedback).Error
	if err != nil {
		libx.Err(c, 500, "创建失败", err)
		return
	}
	libx.Ok(c, "创建成功", gin.H{
		"user":     user.Username,
		"question": feedback.Question,
	})
}

func UpdateFeedback(c *gin.Context) {
	var feedback Q_A_dto.Answer
	err := c.ShouldBindJSON(&feedback)
	if err != nil {
		libx.Err(c, 400, "json q_a 绑定错误", err)
		return
	}
	var users user_entity.MundoUser
	err = dbx.DB.Table("mundo_users").Where("username=?", feedback.User).Find(&users).Error
	uid := libx.Uid(c)
	var n int64
	var Feedback Q_A_entity.Feedback
	err = dbx.DB.Table("feedbacks").Where("question=? and uid=?", feedback.Question, users.ID).Find(&Feedback).Count(&n).Error
	if err != nil {
		libx.Err(c, 500, "查找失败", err)
		return
	}
	if n == 0 {
		libx.Err(c, 400, "问题不存在", err) //?
		return
	}
	err = dbx.DB.Model(&Feedback).Updates(map[string]interface{}{
		"RespondentId": uid,
		"Answer":       feedback.Answer,
	}).Error
	if err != nil {
		libx.Err(c, 50, "更新失败", err)
		return
	}
	var user user_entity.MundoUser
	err = dbx.DB.Table("mundo_users").Where("id=?", uid).Find(&user).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	libx.Ok(c, "更新成功", gin.H{
		"respondent": user.Username,
		"answer":     feedback.Answer,
	})
}
func DeleteFeedback(c *gin.Context) {
	var feedback Q_A_dto.Send
	err := c.ShouldBindJSON(&feedback)
	if err != nil {
		libx.Err(c, 400, "json q_a 绑定错误", err)
		return
	}
	uid := libx.Uid(c)
	var n int64
	var Feedback Q_A_entity.Feedback
	err = dbx.DB.Table("feedbacks").Where("question=? and uid=?", feedback.Question, uid).Find(&Feedback).Count(&n).Error
	if err != nil {
		libx.Err(c, 500, "查找失败", err)
		return
	}
	if n == 0 {
		libx.Err(c, 400, "问题不存在", err) //?
		return
	}
	err = dbx.DB.Delete(&Feedback).Error
	if err != nil {
		libx.Err(c, 500, "删除失败", err)
		return
	}
	var user user_entity.MundoUser
	err = dbx.DB.Table("mundo_users").Where("id=?", uid).Find(&user).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	libx.Ok(c, "删除成功", gin.H{
		"user":     user.Username,
		"question": feedback.Question,
	})
}
