package ws

// 用户登录
type loginEvent struct {
	AppID  uint32
	UserID string
	Client *Client
}

// GetKey 获取 key
func (l *loginEvent) GetKey() string {
	return GetUserKey(l.AppID, l.UserID)
}
