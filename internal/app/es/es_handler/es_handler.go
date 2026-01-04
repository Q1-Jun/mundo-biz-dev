package es_handler

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/esx"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/es/es_dto"
	"github.com/yuuki798/TimerMe3/internal/app/qa/qa_handler"
	"github.com/yuuki798/TimerMe3/internal/model"
	"gorm.io/datatypes"
	"net/http"
	"strconv"
)

func CreateIndex(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req es_dto.CreateIndexReq
	if err = c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.IndexName == "" {
		libx.Err(c, http.StatusBadRequest, "索引不能为空", nil)
		return
	}

	// 3. 业务逻辑
	exist := esx.CreateIndex(req.IndexName)
	if exist {
		libx.Err(c, http.StatusBadRequest, "索引已存在", nil)
		return
	}
	libx.Ok(c, "创建成功", nil)
}

func CreateDocument(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req es_dto.CreateDocumentReq
	if err = c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.IndexName == "" {
		libx.Err(c, http.StatusBadRequest, "索引不能为空", nil)
		return
	}

	marshal, err := json.Marshal(req.Body)
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}
	// 3. 业务逻辑
	err = esx.IndexDocument(req.IndexName, string(marshal))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "创建失败", err)
		return
	}
	libx.Ok(c, "创建成功", nil)
}

func GetDocument(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req es_dto.GetDocumentReq
	if err = c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.IndexName == "" {
		libx.Err(c, http.StatusBadRequest, "索引不能为空", nil)
		return
	}

	// 3. 业务逻辑
	result, err := esx.GetDocument(req.IndexName, req.DocId)
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "查询失败", err)
		return
	}
	libx.Ok(c, "查询成功", gin.H{
		"result": result,
	})
}

func UpdateDocument(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req es_dto.UpdateDocumentReq
	if err = c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.IndexName == "" {
		libx.Err(c, http.StatusBadRequest, "索引不能为空", nil)
		return
	}

	marshal, err := json.Marshal(req.Body)
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 3. 业务逻辑
	ok, err := esx.UpdateDocument(req.IndexName, req.DocId, string(marshal))
	if !ok {
		libx.Err(c, http.StatusBadRequest, "更新失败", nil)
		return
	}
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "更新失败", err)
		return
	}
	libx.Ok(c, "更新成功", nil)
}

func DeleteDocument(c *gin.Context) {
	// 1. 获取参数
	var err error
	var req es_dto.GetDocumentReq
	if err = c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 2. 参数校验
	if req.IndexName == "" {
		libx.Err(c, http.StatusBadRequest, "索引不能为空", nil)
		return
	}

	// 3. 业务逻辑
	err = esx.DeleteDocument(req.IndexName, req.DocId)
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "删除失败", err)
		return
	}
	libx.Ok(c, "删除成功", nil)
}

// 真题认证
func CertExam(c *gin.Context) {
	var err error
	var QuestionPost model.QuestionPost
	var req es_dto.CertExamReq

	// 绑定请求参数
	if err = c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 检查Term是否是有效值
	if req.Term != "mid" && req.Term != "en-sg" {
		libx.Err(c, http.StatusBadRequest, "Term只能是mid或者en-sg", nil)
		return
	}

	// 获取帖子信息
	err = dbx.DB.Where("id=?", req.QuestionPostID).First(&QuestionPost).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取帖子失败", err)
		return
	}

	// 切换考试状态
	QuestionPost.Exam = !QuestionPost.Exam
	if QuestionPost.Exam {
		// 创建请求
		err = dbx.DB.Create(&req).Error
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, "保存请求失败", err)
			return
		}
	} else {
		// 查找并删除请求
		err = dbx.DB.Where("id=?", req.QuestionPostID).First(&req).Error
		if err != nil {
			libx.Err(c, http.StatusNotFound, "未找到符合条件的请求", err)
			return
		}
		err = dbx.DB.Delete(&req).Error
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, "删除请求失败", err)
			return
		}
	}

	// 返回成功
	libx.Ok(c, "设置成功", nil)
}

func GetExam(c *gin.Context) {

	var err error
	var req es_dto.CertExamReq
	term := c.DefaultQuery("term", "")         // 获取 term 参数，默认值为空
	semester := c.DefaultQuery("semester", "") // 获取 semester 参数，默认值为空
	num := c.DefaultQuery("num", "")           // 获取 num 参数，默认值为空
	subject := c.DefaultQuery("subject", "")   // 获取 subject 参数，默认值为空

	if term == "" || semester == "" || num == "" || subject == "" {
		libx.Err(c, http.StatusBadRequest, "缺少必要的查询参数", nil)
		return
	}
	var QuestionPost model.QuestionPost
	err = dbx.DB.Where("term = ? AND semester = ? AND num = ? AND subject = ?", term, semester, num, subject).First(&req).Error
	if err != nil {
		libx.Err(c, http.StatusNotFound, "未找到对应的 req", err)
		return
	}
	err = dbx.DB.Where("id=?", req.QuestionPostID).First(&QuestionPost).Error
	if err != nil {
		libx.Err(c, http.StatusNotFound, "未找到对应的 QuestionPost", err)
		return
	}
	libx.Ok(c, "查询成功", QuestionPost)
}

// 获取待审核的数量
func GetAuditCounts(c *gin.Context) {
	// 获取待审核的帖子数量
	var postCount int64
	err := dbx.DB.Model(&model.QuestionPost{}).Where("status = ?", "pending").Count(&postCount).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取待审核帖子数量失败"})
		return
	}

	// 获取待审核的答案数量
	var answerCount int64
	err = dbx.DB.Model(&model.Answer{}).Where("status = ?", "pending").Count(&answerCount).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取待审核答案数量失败"})
		return
	}

	// 获取待审核的更新请求数量
	var updateRequestCount int64
	err = dbx.DB.Model(&model.QuestionPostUpdateRequest{}).Where("status = ?", "pending").Count(&updateRequestCount).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取待审核更新请求数量失败"})
		return
	}

	// 返回统计数据
	c.JSON(http.StatusOK, gin.H{
		"pending_posts":           postCount,
		"pending_answers":         answerCount,
		"pending_update_requests": updateRequestCount,
	})
}

// 显示待审核帖子
func GetPendingPost(c *gin.Context) {
	var posts []model.QuestionPost

	// 按 `created_at` 升序排列查询 `pending` 状态的帖子
	err := dbx.DB.Where("status = ?", "pending").Order("created_at ASC").Find(&posts).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询待审核帖子失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取待审核帖子成功",
		"data":    posts,
	})
}

// 显示未审核的答案
func GetPendingAnswers(c *gin.Context) {
	var answers []model.Answer

	// 按 created_at 升序排列查询 pending 状态的答案
	err := dbx.DB.Where("status = ?", "pending").Order("created_at ASC").Find(&answers).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询未审核答案失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取未审核回答成功",
		"data":    answers,
	})
}

// 审核帖子更新请求
func ApproveUpdateRequest(c *gin.Context) {
	QuestionPostID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "帖子的编号必须是数字"})
		return
	}
	var QuestionPost model.QuestionPost
	err = dbx.DB.Unscoped().Where("id=?", QuestionPostID).First(&QuestionPost).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到符合条件的帖子"})
		return
	}
	var updateRequest model.QuestionPostUpdateRequest
	err = dbx.DB.Where("post_id=?", QuestionPostID).Where("status=?", "pending").First(&updateRequest).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到待审核的更新请求"})
		return
	}

	// 从JSON获取审核决策参数
	var req struct {
		Decision        string `json:"decision"`         // "approve" 或 "reject"
		RejectionReason string `json:"rejection_reason"` // 拒绝理由
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求数据"})
		return
	}

	if req.Decision == "approve" {
		// 仅更新不为空的字段
		if updateRequest.Title != "" {
			QuestionPost.Title = updateRequest.Title
		}
		if updateRequest.Content != "" {
			QuestionPost.Content = updateRequest.Content
		}
		// 处理 tags 字段
		if len(updateRequest.Tags) > 0 {
			// 将 datatypes.JSON 转换为 []string
			var tags []string
			err := json.Unmarshal([]byte(updateRequest.Tags), &tags)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "标签解析失败"})
				return
			}
			// 只有在 tags 有效时才更新
			if qa_handler.IsValidTags(tags) {
				tagsJSON, err := json.Marshal(tags)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "标签转换失败"})
					return
				}
				QuestionPost.Tags = datatypes.JSON(tagsJSON)
			}
		}
		// 处理图片字段，避免空值覆盖
		if len(updateRequest.Picture) > 0 {
			pictureJSON, err := json.Marshal(updateRequest.Picture)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "图片路径转换失败"})
				return
			}
			QuestionPost.Picture = datatypes.JSON(pictureJSON)
		}
		QuestionPost.Status = "approved" // 通过审核后设置状态
		// 保存更新后的帖子
		if err := dbx.DB.Save(&QuestionPost).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新帖子失败"})
			return
		}
		// 删除更新请求
		if err := dbx.DB.Delete(&updateRequest).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "删除更新请求失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "更新请求已通过"})
	} else if req.Decision == "reject" {
		// 创建拒绝记录
		if req.RejectionReason == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "拒绝理由不能为空"})
			return
		}
		rejectionRecord := model.RejectionRecord{
			PostID: uint(updateRequest.PostID), // 记录被拒绝的帖子 ID
			Reason: req.RejectionReason,
		}
		if err := dbx.DB.Create(&rejectionRecord).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存拒绝记录失败"})
			return
		}
		// 删除更新请求
		if err := dbx.DB.Delete(&updateRequest).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "删除更新请求失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "更新请求已被拒绝", "rejection_reason": req.RejectionReason})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的决策，必须是 'approve' 或 'reject'"})
	}
}

// 显示未审核的更新请求
func GetPendingUpdateRequests(c *gin.Context) {
	var updateRequests []model.QuestionPostUpdateRequest

	// 按 created_at 升序排列查询 pending 状态的更新请求
	err := dbx.DB.Where("status = ?", "pending").Order("created_at ASC").Find(&updateRequests).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询未审核更新请求失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取未审核更新请求成功",
		"data":    updateRequests,
	})
}

// 更新帖子为官方帖子
func OfficalRecognition(c *gin.Context) {
	var QuestionPost model.QuestionPost
	err := dbx.DB.Where("id=?", c.Param("id")).First(&QuestionPost).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询帖子失败"})
		return
	}
	QuestionPost.Official = true
	if err := dbx.DB.Save(&QuestionPost).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新帖子失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "认证成功",
		"data":    QuestionPost,
	})
}

// 审核帖子
func ApprovePost(c *gin.Context) {
	postID := c.Param("id")
	var post model.QuestionPost
	// 仅查询 `pending` 状态的帖子
	if err := dbx.DB.Where("id = ? AND status = ?", postID, "pending").First(&post).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到待审核的帖子"})
		return
	}

	// 从JSON获取审核决策参数
	var req struct {
		Decision        string `json:"decision"`         // "approve" 或 "reject"
		RejectionReason string `json:"rejection_reason"` // 拒绝理由
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求数据"})
		return
	}

	if req.Decision == "approve" {
		// 更新帖子状态为已审核
		if err := dbx.DB.Model(&post).Update("status", "approved").Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "审核帖子失败"})
			return
		}
		// 更新答案计数（仅统计已通过审核的答案）
		var answerCount int64
		err := dbx.DB.Model(&model.Answer{}).Where("question_post_id = ? AND status = ?", postID, "approved").Count(&answerCount).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取答案失败"})
			return
		}
		// 更新 `AnswerCount`
		post.AnswerCount = int(answerCount)
		if err := dbx.DB.Save(&post).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存帖子失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "帖子已通过审核"})
	} else if req.Decision == "reject" {
		// 必须提供拒绝理由
		if req.RejectionReason == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "拒绝理由不能为空"})
			return
		}
		// 创建拒绝记录
		rejectionRecord := model.RejectionRecord{
			PostID: post.ID,
			Reason: req.RejectionReason,
		}
		if err := dbx.DB.Create(&rejectionRecord).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存拒绝记录失败"})
			return
		}
		// 更新帖子状态为 `rejected`
		if err := dbx.DB.Model(&post).Update("status", "rejected").Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "拒绝帖子失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "帖子已被拒绝", "rejection_reason": req.RejectionReason})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的决策，必须是 'approve' 或 'reject'"})
	}
}

// 审核答案
func ApproveAnswer(c *gin.Context) {
	answerID := c.Param("id")
	var answer model.Answer
	if err := dbx.DB.First(&answer, answerID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到该答案"})
		return
	}

	// 从JSON获取审核决策参数
	var req struct {
		Decision        string `json:"decision"`         // "approve" 或 "reject"
		RejectionReason string `json:"rejection_reason"` // 拒绝理由
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求数据"})
		return
	}

	// 审核决策
	if req.Decision == "approve" {
		// 更新答案状态为已审核
		if err := dbx.DB.Model(&answer).Update("status", "approved").Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "审核答案失败"})
			return
		}
		// 更新帖子中的 AnswerCount
		var post model.QuestionPost
		if err := dbx.DB.First(&post, answer.QuestionPostID).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取帖子失败"})
			return
		}
		// 查找所有已审核的答案，更新 AnswerCount
		var answers []model.Answer
		err := dbx.DB.Where("question_post_id = ? AND status = ?", post.ID, "approved").Find(&answers).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取答案失败"})
			return
		}
		post.AnswerCount = len(answers)
		// 保存更新后的帖子
		if err := dbx.DB.Save(&post).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存帖子失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "答案已通过审核"})
	} else if req.Decision == "reject" {
		// 创建拒绝记录
		if req.RejectionReason == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "拒绝理由不能为空"})
			return
		}
		rejectionRecord := model.RejectionRecord{
			PostID: uint(answer.QuestionPostID), // 注意，拒绝记录中的 PostID 关联的是问题帖 ID
			Reason: req.RejectionReason,
		}
		if err := dbx.DB.Create(&rejectionRecord).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存拒绝记录失败"})
			return
		}
		// 更新答案状态为拒绝
		if err := dbx.DB.Model(&answer).Update("status", "rejected").Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "拒绝答案失败"})
			return
		}
		// 更新帖子的 AnswerCount（如果答案被拒绝，通常需要减少帖子的回答数量）
		var post model.QuestionPost
		if err := dbx.DB.First(&post, answer.QuestionPostID).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取帖子失败"})
			return
		}
		// 查找所有已审核的答案，更新 AnswerCount
		var answers []model.Answer
		err := dbx.DB.Where("question_post_id = ? AND status = ?", post.ID, "approved").Find(&answers).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取答案失败"})
			return
		}
		post.AnswerCount = len(answers)
		// 保存更新后的帖子
		if err := dbx.DB.Save(&post).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存帖子失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "答案已被拒绝", "rejection_reason": req.RejectionReason})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的决策，必须是 'approve' 或 'reject'"})
	}
}
