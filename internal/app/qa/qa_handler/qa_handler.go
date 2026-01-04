package qa_handler

import (
	"encoding/json"
	"fmt"
	"github.com/trancecho/mundo-proto-sdk/rconst"
	"github.com/trancecho/ragnarok/rrdb"
	"net/http"
	"sort"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/ginx/rdsx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/qa/qa_dto"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_entity"
	"github.com/yuuki798/TimerMe3/internal/i"
	"github.com/yuuki798/TimerMe3/internal/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	MinioAvatarPrefix = "https://objectstorageapi.bja.sealos.run/gmpplimb-tmp-avatar/"
)

// 创建帖子
func CreateQuestionPost(c *gin.Context) {
	var req qa_dto.CreateQreq
	var QuestionPost model.QuestionPost
	uid := libx.Uid(c)

	// 绑定表单数据
	if err := c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "表单数据绑定失败", err)
		return
	}

	// 验证标签是否有效并检查标签是否存在于数据库中
	if err := validateTags(&req.Tags); err != nil {
		libx.Err(c, http.StatusBadRequest, "标签验证失败", err)
		return
	}

	// 处理图片文件并获取二进制数据
	pictureData, err := handleFileUpload(c)
	if err != nil {
		return
	}

	// 将 tags 转换为 JSON 格式
	tagsJSON, err := json.Marshal(req.Tags)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "标签转换失败", err)
		return
	}

	pictureJSON, err := json.Marshal(pictureData)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "图片转换失败", err)
		return
	}

	// 创建帖子
	QuestionPost.Uid = uid
	QuestionPost.Title = req.Title
	QuestionPost.Content = req.Content
	QuestionPost.Picture = datatypes.JSON(pictureJSON) // 存储图片的二进制数据（JSON格式）
	QuestionPost.Tags = datatypes.JSON(tagsJSON)       // 存储经过过滤后的标签
	QuestionPost.AnswerCount = 0                       // 初始回答数为 0
	QuestionPost.Status = "pending"
	QuestionPost.Exam = false
	QuestionPost.Official = false

	// 保存到数据库
	err = dbx.DB.Create(&QuestionPost).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "创建帖子失败", err)
		return
	}
	i.FeishuClientGlobal.SendAuditEvent(model.FeishuAuditEvent{
		Type: "question",
		Url:  "https://mundo.trancecho.top/qanda/" + strconv.Itoa(int(QuestionPost.ID)),
		Content: func() string {
			content, _ := json.Marshal(QuestionPost)
			return string(content)
		}(),
		Title: "帖子发布审核",
		Id:    strconv.Itoa(int(QuestionPost.ID)),
	})

	// 返回成功响应
	libx.Ok(c, "帖子审核中", gin.H{
		"QuestionPost": QuestionPost,
	})
}

// 更新帖子
func UpdateQuestionPost(c *gin.Context) {
	var QuestionPost model.QuestionPost
	var req qa_dto.UpdateQreq
	uid := libx.Uid(c) // 获取当前用户的 UID

	// 获取帖子ID
	QuestionPostID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "帖子的编号必须是数字", err)
		return
	}

	// 获取帖子内容
	err = dbx.DB.Where("id = ? AND uid = ?", QuestionPostID, uid).First(&QuestionPost).Error
	if err != nil {
		libx.Err(c, http.StatusNotFound, "未找到符合条件的帖子", err)
		return
	}

	// 绑定请求数据
	if err := c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "表单数据绑定失败", err)
		return
	}

	// 如果用户提供了标签且标签有效，才进行标签验证
	if len(req.Tags) > 0 && IsValidTags(req.Tags) {
		// 验证标签是否有效并检查标签是否存在于数据库中
		if err := validateTags(&req.Tags); err != nil {
			libx.Err(c, http.StatusBadRequest, "标签验证失败", err)
			return
		}
	}

	// 处理图片文件并获取二进制数据
	pictureData, err := handleFileUpload(c)
	if err != nil {
		return
	}

	// 判断是否需要更新
	hasUpdates := checkForUpdates(QuestionPost, req.Title, req.Content, req.Tags, pictureData)

	// 如果没有实际更新，返回
	if !hasUpdates {
		libx.Err(c, http.StatusBadRequest, "没有任何实际更新，不能提交空的请求", nil)
		return
	}

	// 处理更新请求
	if QuestionPost.Status == "pending" {
		// 更新帖子内容、标签和图片数据
		updatePost(c, &QuestionPost, req.Title, req.Content, req.Tags, pictureData)
	} else if QuestionPost.Status == "approved" {
		// 提交待审核更新请求
		submitUpdateRequest(c, QuestionPostID, req.Title, req.Content, req.Tags, pictureData)
	} else {
		libx.Err(c, http.StatusForbidden, "无法修改该状态的帖子", nil)
	}
}

// 删除帖子
func DelQuestionPost(c *gin.Context) {
	var QuestionPost model.QuestionPost
	uid := libx.Uid(c)
	// 获取 QuestionPostID
	QuestionPostID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "帖子的编号必须是数字", err)
		return
	}

	// 查找帖子
	err = dbx.DB.Where("id=? AND uid=?", QuestionPostID, uid).First(&QuestionPost).Error
	if err != nil {
		libx.Err(c, http.StatusNotFound, "未找到符合条件的帖子", err)
		return
	}

	// 删除帖子
	err = dbx.DB.Delete(&QuestionPost).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "删除帖子失败", err)
		return
	}

	libx.Ok(c, "删除帖子成功", nil)
}

// 恢复已删除的帖子
func RestoreQuestionPost(c *gin.Context) {
	var QuestionPost model.QuestionPost
	uid := libx.Uid(c)
	QuestionPostID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "帖子的编号必须是数字", err)
		return
	}

	err = dbx.DB.Unscoped().Where("id=? AND uid=? AND deleted_at IS NOT NULL", QuestionPostID, uid).First(&QuestionPost).Error
	if err != nil {
		libx.Err(c, http.StatusNotFound, "未找到符合条件的已删除帖子", err)
		fmt.Println("Post not found:", err)
		return
	}

	err = dbx.DB.Unscoped().Model(&QuestionPost).Update("deleted_at", nil).Error

	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "恢复帖子失败", err)
		return
	}

	libx.Ok(c, "恢复帖子成功", gin.H{
		"QuestionPost.DeletedAt": QuestionPost.DeletedAt,
	})
}

// 创建回答
func CreateAnswer(c *gin.Context) {
	var req qa_dto.CreateAreq
	var Answer model.Answer
	uid := libx.Uid(c)

	QuestionPostID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "帖子的编号必须是数字", err)
		return
	}

	var post model.QuestionPost
	if err := dbx.DB.First(&post, QuestionPostID).Error; err != nil {
		libx.Err(c, http.StatusNotFound, "未找到帖子", err)
		return
	}

	// 绑定表单数据
	if err := c.ShouldBind(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "表单数据绑定失败", err)
		return
	}

	// 处理图片文件并获取二进制数据
	pictureData, err := handleFileUpload(c)
	if err != nil {
		return
	}

	// 将图片数据转换为 JSON 格式
	pictureJSON, err := json.Marshal(pictureData)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "图片转换失败", err)
		return
	}

	// 创建回答
	Answer.Uid = uid
	Answer.Content = req.Content
	Answer.QuestionPostID = QuestionPostID
	Answer.Picture = datatypes.JSON(pictureJSON) // 存储图片的二进制数据（JSON格式）
	Answer.Like = 0                              // 初始点赞数为 0
	Answer.Status = "pending"                    // 待审核

	// 保存到数据库
	err = dbx.DB.Create(&Answer).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "创建回答失败", err)
		return
	}

	_, err = rrdb.NewStreamClient(rdsx.Cache.GetRedis()).Publish(c, rconst.StreamComment, map[string]interface{}{
		"post_id": QuestionPostID,
	})
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "发布评论到流失败", err)
		return
	}
	// 返回成功响应
	libx.Ok(c, "回答审核中", gin.H{
		"Answer": Answer,
	})
}

// 删除答案
func DelAnswer(c *gin.Context) {
	var Answer model.Answer
	uid := libx.Uid(c)

	// 获取 QuestionPostID 和 AnswerID
	QuestionPostID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "帖子的编号必须是数字", err)
		return
	}
	AnswerID, err := strconv.Atoi(c.Param("answerid"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "答案的编号必须是数字", err)
		return
	}

	// 查找答案
	err = dbx.DB.Where("id=? and Uid=?", AnswerID, uid).First(&Answer).Error
	if err != nil {
		libx.Err(c, http.StatusNotFound, "未找到符合条件的答案", err)
		return
	}

	// 获取对应的帖子
	var QuestionPost model.QuestionPost
	err = dbx.DB.Where("id=?", QuestionPostID).First(&QuestionPost).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取帖子失败", err)
		return
	}

	// 删除答案
	err = dbx.DB.Delete(&Answer).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "删除答案失败", err)
		return
	}

	// 更新帖子的答案数量
	QuestionPost.AnswerCount -= 1
	if QuestionPost.AnswerCount < 0 {
		QuestionPost.AnswerCount = 0 // 防止答案数量为负数
	}
	err = dbx.DB.Save(&QuestionPost).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "更新帖子答案数量失败", err)
		return
	}

	libx.Ok(c, "删除答案成功", nil)
}

// 搜索帖子
func SearchQuestion(c *gin.Context) {
	var req qa_dto.SearchQreq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求绑定失败", "details": err.Error()})
		return
	}

	// 如果搜索条件为空，返回错误
	if req.Message == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "关键词不能为空"})
		return
	}

	var questionPosts []model.QuestionPost
	query := dbx.DB.Table("question_posts").Where("status = ?", "approved")

	// 判断搜索类型
	switch req.SearchType {
	case "normal":
		// 按 title 和 content 搜索
		query = query.Where("title LIKE ? OR content LIKE ?", "%"+req.Message+"%", "%"+req.Message+"%")
	case "tags":
		// 按 tags 搜索
		// 将 message 与 tags 进行匹配（这里假设 tags 是一个 JSON 数组）
		query = query.Where("JSON_UNQUOTE(JSON_EXTRACT(tags, '$[*]')) LIKE ?", "%"+req.Message+"%")
	default:
		// 无效的 search_type
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的搜索类型"})
		return
	}

	// 执行查询
	err := query.Order("created_at DESC").Find(&questionPosts).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "数据库查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"QuestionPosts": questionPosts})
}

// 获取问题及其所有答案
func GetQuestionWithAnswers(c *gin.Context) {
	var QuestionPost model.QuestionPost
	var Answers []model.Answer

	// 获取 QuestionPostID
	QuestionPostID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "帖子的编号必须是数字", err)
		return
	}

	// 查找帖子，确保是已审核的帖子
	err = dbx.DB.Where("id=? AND status!=?", QuestionPostID, "rejected").First(&QuestionPost).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			libx.Err(c, http.StatusNotFound, "未找到符合条件的帖子", err)
		} else {
			libx.Err(c, http.StatusInternalServerError, "数据库查询错误", err)
		}
		return
	}

	// 查找帖子的所有已审核答案
	err = dbx.DB.Where("question_post_id=? AND status=?", QuestionPostID, "approved").Find(&Answers).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取答案失败", err)
		return
	}
	type AnswerWithInfo struct {
		model.Answer
		Avatar    string `json:"avatar"`     // 添加头像字段
		Username  string `json:"username"`   // 添加用户名字段
		CreatedAt string `json:"created_at"` // 添加创建时间字段
	}
	// 1. 收集所有用户 ID
	userIDs := make([]uint, 0, len(Answers))
	for _, answer := range Answers {
		userIDs = append(userIDs, answer.Uid)
	}

	userIDs = append(userIDs, QuestionPost.Uid)

	// 2. 一次性查出所有头像
	type UserAvatar struct {
		ID         int
		AvatarData []byte
		Avatar     string
		Username   string `json:"username"`
	}
	var userInfo []UserAvatar
	err = dbx.DB.Model(&user_entity.MundoUser{}).
		Where("id IN ?", userIDs).
		Select("id", "avatar", "avatar_data", "username").
		Find(&userInfo).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取用户头像失败", err)
		return
	}
	//
	//// 3. 构建 map 方便匹配
	//uid2avatardata := make(map[int][]byte)
	uid2info := make(map[int]UserAvatar)
	for _, a := range userInfo {
		//uid2avatardata[a.ID] = a.AvatarData
		uid2info[a.ID] = a
	}

	// 4. 构建结果
	var answersWithInfo []AnswerWithInfo
	for _, answer := range Answers {
		//avatarData := uid2avatardata[int(answer.Uid)]
		info := uid2info[int(answer.Uid)]
		var avatarUrl string
		if info.Avatar == "" {
			avatarUrl = ""
		} else {
			avatarUrl = info.Avatar
		}

		answersWithInfo = append(answersWithInfo, AnswerWithInfo{
			Answer:    answer,
			Avatar:    avatarUrl,
			Username:  info.Username,
			CreatedAt: answer.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	// 加一次帖子的浏览量
	err = dbx.DB.Model(&model.QuestionPost{}).Where("id = ?", QuestionPostID).
		UpdateColumn("view", gorm.Expr("view + ?", 1)).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "更新帖子浏览量失败", err)
		return
	}

	type QuestionPostResponse struct {
		model.QuestionPost
		Username  string `json:"username"`   // 添加用户名字段
		CreatedAt string `json:"created_at"` // 添加创建时间字段
	}

	libx.Ok(c, "获取问题及其答案成功", gin.H{
		"QuestionPost": QuestionPostResponse{
			QuestionPost: QuestionPost,
			Username:     uid2info[int(QuestionPost.Uid)].Username,
			CreatedAt:    QuestionPost.CreatedAt.Format("2006-01-02 15:04:05"),
		},
		//"Answers":      Answers,
		"Answers": answersWithInfo,
	})
}

// 点赞/撤回点赞
func ToggleLike(c *gin.Context) {
	answerID, err := strconv.Atoi(c.Param("answerid"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "Invalid answer ID", err)
		return
	}

	uid := libx.Uid(c) // 获取当前用户的 ID

	// 直接在函数内处理点赞/撤回点赞逻辑
	var like model.Like
	db := dbx.DB

	// 检查是否已点赞
	result := db.Where("answer_id = ? AND uid = ?", answerID, uid).First(&like)

	isLiked := false
	if result.Error != nil {
		// 如果没有找到点赞记录，表示用户未点赞，创建点赞记录
		like = model.Like{AnswerID: uint(answerID), Uid: uid}
		result = db.Create(&like)
		if result.Error != nil {
			libx.Err(c, http.StatusInternalServerError, result.Error.Error(), result.Error)
			return
		}

		// 更新答案的点赞数
		var answer model.Answer
		result = db.First(&answer, answerID)
		if result.Error != nil {
			libx.Err(c, http.StatusInternalServerError, result.Error.Error(), result.Error)
			return
		}
		answer.Like++
		db.Save(&answer)
		isLiked = true // 现在是点赞状态
	} else {
		// 如果找到点赞记录，表示用户已点赞，删除点赞记录
		result = db.Delete(&like)
		if result.Error != nil {
			libx.Err(c, http.StatusInternalServerError, result.Error.Error(), result.Error)
			return
		}

		// 更新答案的点赞数
		var answer model.Answer
		result = db.First(&answer, answerID)
		if result.Error != nil {
			libx.Err(c, http.StatusInternalServerError, result.Error.Error(), result.Error)
			return
		}
		answer.Like--
		db.Save(&answer)
		isLiked = false // 现在是取消点赞状态
	}

	// 返回点赞状态
	response := map[string]interface{}{
		"isLiked": isLiked,
	}
	libx.Ok(c, "", response)
}

// 点赞/撤回点赞帖子
func TogglePostLike(c *gin.Context) {
	postID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "Invalid post ID", err)
		return
	}
	uid := libx.Uid(c) // 获取当前用户的 ID

	// 直接在函数内处理点赞/撤回点赞逻辑
	var postLike model.PostLike
	db := dbx.DB

	// 检查是否已点赞
	result := db.Where("post_id = ? AND uid = ?", postID, uid).First(&postLike)
	isLiked := false

	if result.Error != nil {
		// 如果没有找到点赞记录，表示用户未点赞，创建点赞记录
		postLike = model.PostLike{PostID: uint(postID), Uid: uid}
		result = db.Create(&postLike)
		if result.Error != nil {
			libx.Err(c, http.StatusInternalServerError, result.Error.Error(), result.Error)
			return
		}

		// 更新帖子的点赞数
		var post model.QuestionPost
		result = db.First(&post, postID)
		if result.Error != nil {
			libx.Err(c, http.StatusInternalServerError, result.Error.Error(), result.Error)
			return
		}
		post.Collection++ // 假设Collection字段用于存储点赞数
		db.Save(&post)
		isLiked = true // 现在是点赞状态
	} else {
		// 如果找到点赞记录，表示用户已点赞，删除点赞记录
		result = db.Delete(&postLike)
		if result.Error != nil {
			libx.Err(c, http.StatusInternalServerError, result.Error.Error(), result.Error)
			return
		}

		// 更新帖子的点赞数
		var post model.QuestionPost
		result = db.First(&post, postID)
		if result.Error != nil {
			libx.Err(c, http.StatusInternalServerError, result.Error.Error(), result.Error)
			return
		}
		post.Collection-- // 减少点赞数
		db.Save(&post)
		isLiked = false // 现在是取消点赞状态
	}

	// 返回点赞状态
	response := map[string]interface{}{
		"isLiked": isLiked,
	}
	libx.Ok(c, "", response)
}

// 获取用户在某个帖子页面内对所有回答的点赞状态
func GetLikesStatusForAnswers(c *gin.Context) {
	uid := libx.Uid(c)
	QuestionPostID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "帖子的编号必须是数字", err)
		return
	}

	var answers []model.Answer
	if err := dbx.DB.Where("question_post_id = ? AND status = ?", QuestionPostID, "approved").Find(&answers).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取回答失败", err)
		return
	}

	// 查询用户对这些回答的点赞记录
	var likes []model.Like
	if err := dbx.DB.Where("uid = ? AND answer_id IN ?", uid, getAnswerIDs(answers)).Find(&likes).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "查询点赞记录失败", err)
		return
	}

	// 构造返回结果
	likesStatus := make([]map[string]interface{}, len(answers))
	for i, answer := range answers {
		isLiked := false
		for _, like := range likes {
			if like.AnswerID == answer.ID {
				isLiked = true
				break
			}
		}
		likesStatus[i] = map[string]interface{}{
			"answer_id": answer.ID,
			"is_liked":  isLiked,
		}
	}

	libx.Ok(c, "获取点赞状态成功", gin.H{
		"likes_status": likesStatus,
	})
}

// 从回答列表中提取所有回答的 ID（内联函数）
func getAnswerIDs(answers []model.Answer) []uint {
	answerIDs := make([]uint, len(answers))
	for i, answer := range answers {
		answerIDs[i] = answer.ID
	}
	return answerIDs
}

// 答疑首页
func GetRecentAndHotPosts(c *gin.Context) {
	var recentPosts []model.QuestionPost
	var allPosts []model.QuestionPost

	// 获取最近发布的已审核帖子（按创建时间降序，最多 50 条）
	err := dbx.DB.Where("status = ?", "approved").Order("created_at desc").Limit(50).Find(&recentPosts).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取最近帖子失败", err)
		return
	}

	// 获取所有已审核的帖子（用于计算热度）
	err = dbx.DB.Where("status = ?", "approved").Find(&allPosts).Error
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取所有帖子失败", err)
		return
	}

	// 计算热度并排序
	sort.Slice(allPosts, func(i, j int) bool {
		hotnessI := allPosts[i].View + allPosts[i].AnswerCount*2 // 热度公式：浏览量 + 答案数量 * 2
		hotnessJ := allPosts[j].View + allPosts[j].AnswerCount*2
		return hotnessI > hotnessJ
	})

	// 获取热度最高的 10 条已审核帖子
	var hotPosts []model.QuestionPost
	if len(allPosts) > 10 {
		hotPosts = allPosts[:10]
	} else {
		hotPosts = allPosts
	}

	libx.Ok(c, "欢迎", gin.H{
		"recentPosts": recentPosts,
		"hotPosts":    hotPosts,
	})
}

// 通过帖子 ID 获取图片路径
func GetQuestionPostPictures(c *gin.Context) {
	var QuestionPost model.QuestionPost
	QuestionPostID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "帖子的编号必须是数字", err)
		return
	}

	// 查找帖子
	err = dbx.DB.Where("id=?", QuestionPostID).First(&QuestionPost).Error
	if err != nil {
		libx.Err(c, http.StatusNotFound, "未找到符合条件的帖子", err)
		return
	}

	// 解析存储的图片 JSON 格式的 Base64 字符串
	var pictureData []string
	if len(QuestionPost.Picture) > 0 {
		// 解析 JSON 格式的 Base64 字符串
		err := json.Unmarshal([]byte(QuestionPost.Picture), &pictureData)
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, "解析图片数据失败", err)
			return
		}
	}

	// 如果没有图片数据，返回空数组
	if len(pictureData) == 0 {
		pictureData = []string{}
	}

	libx.Ok(c, "获取帖子图片成功", gin.H{
		"pictures": pictureData, // 返回 Base64 编码的图片数据
	})
}

// 通过回答 ID 获取图片路径
func GetAnswerPictures(c *gin.Context) {
	var Answer model.Answer
	AnswerID, err := strconv.Atoi(c.Param("answerid"))
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "答案的编号必须是数字", err)
		return
	}

	// 查找答案
	err = dbx.DB.Where("id=?", AnswerID).First(&Answer).Error
	if err != nil {
		libx.Err(c, http.StatusNotFound, "未找到符合条件的答案", err)
		return
	}

	// 解析存储的图片 JSON 格式的 Base64 字符串
	var pictureData []string
	if len(Answer.Picture) > 0 {
		// 解析 JSON 格式的 Base64 字符串
		err := json.Unmarshal([]byte(Answer.Picture), &pictureData)
		if err != nil {
			libx.Err(c, http.StatusInternalServerError, "解析图片数据失败", err)
			return
		}
	}

	// 如果没有图片数据，返回空数组
	if len(pictureData) == 0 {
		pictureData = []string{}
	}

	libx.Ok(c, "获取答案图片成功", gin.H{
		"pictures": pictureData, // 返回 Base64 编码的图片数据
	})
}

// 获取当前用户发布的所有帖子
func GetQuestionUserPosted(c *gin.Context) {
	uid := libx.Uid(c)
	var allPosts []model.QuestionPost
	var approvedPosts []model.QuestionPost
	var pendingPosts []model.QuestionPost

	// 查询所有帖子
	if err := dbx.DB.Where("uid = ?", uid).Find(&allPosts).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取帖子失败", err)
		return
	}

	// 分类已审核和待审核的帖子
	for _, post := range allPosts {
		if post.Status == "approved" {
			approvedPosts = append(approvedPosts, post)
		} else if post.Status == "pending" {
			pendingPosts = append(pendingPosts, post)
		}
	}

	libx.Ok(c, "获取帖子成功", gin.H{
		"allPosts":      allPosts,
		"approvedPosts": approvedPosts,
		"pendingPosts":  pendingPosts,
	})
}

// 获取问题列表
func GetQuestionList(c *gin.Context) {
	var questionPosts []model.QuestionPost
	// 从JSON中获取筛选参数
	var requestBody struct {
		Category string `json:"category"`
		Search   string `json:"search"`
		SortBy   string `json:"sortBy"`
		Page     int    `json:"page"`
		PageSize int    `json:"pageSize"`
	}
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		if requestBody.Page == 0 {
			libx.Err(c, http.StatusBadRequest, "传参缺少page字段", nil)
			return
		}
		if requestBody.PageSize == 0 {
			libx.Err(c, http.StatusBadRequest, "传参缺少pageSize字段", nil)
			return
		}
		libx.Err(c, http.StatusBadRequest, "json绑定错误", err)
		return
	}
	if requestBody.Page < 1 {
		requestBody.Page = 1
	}
	if requestBody.PageSize < 1 {
		requestBody.PageSize = 10
	}
	// 构建查询
	query := dbx.DB.Where("status = ?", "approved")
	// 应用分类筛选（tag）
	if requestBody.Category != "" {
		query = query.Where("JSON_CONTAINS(tags, JSON_QUOTE(?))", requestBody.Category)
	}
	// 模糊匹配
	if requestBody.Search != "" {
		query = query.Where("title LIKE ? OR content LIKE ?", "%"+requestBody.Search+"%", "%"+requestBody.Search+"%")
	}
	// 应用排序
	switch requestBody.SortBy {
	case "noAnswer":
		query = query.Where("answer_count = 0").Order("created_at DESC")
	case "new":
		query = query.Order("created_at DESC")
	case "official":
		query = query.Where("official != 0").Order("created_at DESC")
	case "":
		query = query.Order("view DESC, answer_count DESC, created_at DESC")
	}
	// 计算总数
	var total int64
	if err := query.Model(&model.QuestionPost{}).Count(&total).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取问题总数失败", err)
		return
	}
	// 分页查询
	offset := (requestBody.Page - 1) * requestBody.PageSize
	if err := query.Limit(requestBody.PageSize).Offset(offset).Find(&questionPosts).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取问题列表失败", err)
		return
	}

	// 创建包含完整字段的响应
	var responseQuestions []map[string]interface{}
	for _, post := range questionPosts {

		postMap := map[string]interface{}{
			// BaseModel 字段
			"id":         post.ID,
			"created_at": post.CreatedAt,
			"updated_at": post.UpdatedAt,
			"deleted_at": post.DeletedAt,

			// QuestionPost 特有字段
			"uid":          post.Uid,
			"title":        post.Title,
			"content":      post.Content,
			"picture":      post.Picture,
			"view":         post.View,
			"collection":   post.Collection,
			"is_completed": post.IsCompleted,
			"status":       post.Status,
			"answer_count": post.AnswerCount,
			"tags":         post.Tags,
			"exam":         post.Exam,
			"official":     post.Official,
		}
		responseQuestions = append(responseQuestions, postMap)
	}

	libx.Ok(c, "获取问题列表成功", gin.H{
		"questionPosts": responseQuestions,
		"page-information": gin.H{
			"page":     requestBody.Page,
			"pageSize": requestBody.PageSize,
			"total":    total,
		},
	})
}
