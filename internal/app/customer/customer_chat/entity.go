package customer_chat

type Message struct {
	Type     string `json:"type"`
	Content  string `json:"content"`
	Username string `json:"username"`
	Uid      uint   `json:"uid"`
}

const (
	MessageTypeFrontSend = "front_send" // 前端发送消息
	MessageTypeBackSend  = "back_send"  // 后端发送消息
	MessageTypeError     = "error"      // 错误消息
	MessageTypeInfo      = "info"       // 信息消息
)

type CustomerServiceResponse struct {
	GroupID   uint   `json:"group_id"`
	Content   string `json:"content"`
	UID       uint   `json:"uid"`
	Timestamp int64  `json:"timestamp"`
	Message   string `json:"message"`
}
