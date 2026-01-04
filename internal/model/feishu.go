package model

type FeishuAuditEvent struct {
	Type    string `json:"type"`
	Url     string `json:"url"`
	Content string `json:"content"`
	Title   string `json:"title"`
	Id      string `json:"id"` // 用于唯一标识事件
}
