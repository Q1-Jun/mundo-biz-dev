package qa_dto

// 创建帖子时的请求体 (适用于表单格式)
type CreateQreq struct {
	Title   string   `form:"title" binding:"required"`
	Content string   `form:"content" binding:"required"`
	Tags    []string `form:"tags" binding:"required"` // 存储标签
}

// 更新帖子时的请求体 (适用于表单格式)
type UpdateQreq struct {
	Title   string   `form:"title"`
	Content string   `form:"content"`
	Tags    []string `form:"tags"` // 存储标签
}

// 创建回答时的请求体 (适用于表单格式)
type CreateAreq struct {
	Content string `form:"content" binding:"required"` // 回答内容
}

// 搜索请求结构体
type SearchQreq struct {
	Message    string `json:"message"`     // 搜索的关键词
	SearchType string `json:"search_type"` // 指定搜索类型，"normal" 或 "tags"
}
