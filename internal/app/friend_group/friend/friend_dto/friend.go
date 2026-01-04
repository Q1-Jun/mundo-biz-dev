package friend_dto

// AddFriendRequest 发送好友请求的数据格式
type AddFriendRequest struct {
	FriendID uint `json:"friend_id"`
}

// HandleFriendRequest 处理好友请求（接受/拒绝）的数据格式
type HandleFriendRequest struct {
	FriendID uint `json:"friend_id"` // 好友ID
	Status   int  `json:"status"`    // 请求状态，1,同意，2，拒绝
}

// DeleteFriendRequest 删除好友的数据格式
type DeleteFriendRequest struct {
	FriendID uint `json:"friend_id"`
}

// FriendResponse 返回好友信息的数据格式
type FriendResponse struct {
	Username string `json:"username"`
	UserID   uint   `json:"user_id"`
	FriendID uint   `json:"friend_id"`
	Status   int    `json:"status"`
}
