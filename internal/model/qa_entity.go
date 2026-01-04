package model

import (
	"github.com/yuuki798/TimerMe3/core/model"
	"gorm.io/datatypes"
)

// QuestionPost 结构体表示帖子
type QuestionPost struct {
	model.BaseModel
	Uid         uint           `json:"uid"`
	Title       string         `json:"title"`
	Content     string         `json:"content"`
	Picture     datatypes.JSON `json:"picture"` // 使用 datatypes.JSON 存储多个图片的二进制数据（JSON 格式）
	View        int            `json:"view"`
	Collection  int            `json:"collection"`
	IsCompleted bool           `json:"is_completed"`
	Status      string         `json:"status"`
	AnswerCount int            `json:"answer_count"`
	Tags        datatypes.JSON `json:"tags"` // 使用 datatypes.JSON 存储标签（JSON格式）
	Exam        bool           `json:"exam"`
	Official    bool           `json:"official"`
}

// Answer 结构体表示回答
type Answer struct {
	model.BaseModel
	Uid            uint           `json:"uid"`
	Content        string         `json:"content"`
	QuestionPostID int            `json:"question_post_id"` // 显式指定数据库列名
	Picture        datatypes.JSON `json:"picture"`          // 使用 datatypes.JSON 存储多个图片的二进制数据（JSON 格式）
	Like           int            `json:"like"`
	Status         string         `json:"status"` // 状态：待审核（pending），已审核（approved），已拒绝（rejected）
}

// Like 结构体表示点赞信息
type Like struct {
	model.BaseModel
	AnswerID uint `json:"answer_id"`
	Uid      uint `json:"uid"`
}

// PostLike 结构体表示帖子点赞信息
type PostLike struct {
	model.BaseModel
	PostID uint `json:"post_id"`
	Uid    uint `json:"uid"`
}

// ViewRecord 结构体表示浏览记录
type ViewRecord struct {
	model.BaseModel
	UserID uint `json:"user_id"`
	PostID uint `json:"post_id"`
}

// Tag 结构体表示单个标签的信息
type Tag struct {
	model.BaseModel
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

// 拒绝帖子
type RejectionRecord struct {
	model.BaseModel
	PostID uint   `json:"post_id"` // 关联到 QuestionPost表
	Reason string `json:"reason"`  // 拒绝理由
}

// 模拟更新请求（待审核更新）
type QuestionPostUpdateRequest struct {
	model.BaseModel
	PostID  uint           `json:"post_id"`
	Title   string         `json:"title"`
	Content string         `json:"content"`
	Picture datatypes.JSON `json:"picture"` // 使用 datatypes.JSON 存储多个图片的二进制数据（JSON 格式）
	Tags    datatypes.JSON `json:"tags"`
	Status  string         `json:"status"` // 更新的状态（pending, approved, rejected）
}
