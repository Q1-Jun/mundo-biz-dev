package Q_A_dto

// 读取问题时用
type Message struct {
	Content []QandA
}
type QandA struct {
	Question string `json:"question"`
	Answers  string `json:"answers"`
}

// 创建及删除常见问题时用
type Q_A struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// 更新常见问题时用
type Update struct {
	Question    string `json:"question"`
	NewQuestion string `json:"newQuestion"`
	NewAnswer   string `json:"newAnswer"`
}

// 反馈问题时用
type Send struct {
	Question string `json:"question"`
}

// 回答反馈的问题时用
type Answer struct {
	User     string `json:"user"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}
