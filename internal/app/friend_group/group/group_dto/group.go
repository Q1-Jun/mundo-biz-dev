package group_dto

// CreateGroupRequest 创建群组请求数据格式
type CreateGroupRequest struct {
	Name         string `json:"name"`
	Announcement string `json:"announcement"` // 新增群公告字段
}

// JoinGroupRequest 加入群组请求数据格式
type JoinGroupRequest struct {
	GroupID uint `json:"group_id"`
}

// InviteToGroupRequest 邀请进群请求数据格式
type InviteToGroupRequest struct {
	GroupID uint `json:"group_id"`
	UserID  uint `json:"user_id"`
}

// RemoveFromGroupRequest 移除群成员请求数据格式
type RemoveFromGroupRequest struct {
	GroupID uint `json:"group_id"`
	UserID  uint `json:"user_id"`
}

// DisbandGroupRequest 解散群组请求数据格式
type DisbandGroupRequest struct {
	GroupID uint `json:"group_id"`
}

// SetAdminRequest 设置管理员请求数据格式
type SetAdminRequest struct {
	GroupID uint `json:"group_id"`
	UserID  uint `json:"user_id"`
}

// UpdateGroupAnnouncementRequest 更新群公告请求数据格式
type UpdateGroupAnnouncementRequest struct {
	GroupID      uint   `json:"group_id"`     // 群组ID
	Announcement string `json:"announcement"` // 新的群公告内容
}
