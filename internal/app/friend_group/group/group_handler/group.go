package group_handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/group/group_dto"
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/group/group_entity"
	"net/http"
	"strconv"
	"time"
)

// CreateGroup 创建群聊
func CreateGroup(c *gin.Context) {
	var req group_dto.CreateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	userID := libx.Uid(c)
	group := group_entity.Group{Name: req.Name, OwnerID: userID, Announcement: req.Announcement}

	if err := dbx.DB.Create(&group).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "创建群失败", err)
		return
	}

	libx.Ok(c, "群创建成功", gin.H{"group": group})
}

// JoinGroup 用户申请加入群聊
func JoinGroup(c *gin.Context) {
	var req group_dto.JoinGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	userID := libx.Uid(c)

	// 检查群聊是否存在
	var group group_entity.Group
	if err := dbx.DB.First(&group, req.GroupID).Error; err != nil {
		libx.Err(c, http.StatusNotFound, "群聊不存在", err)
		return
	}

	// 检查用户是否已在群聊中
	var existingMember group_entity.GroupMember
	if err := dbx.DB.Where("group_id = ? AND user_id = ?", req.GroupID, userID).First(&existingMember).Error; err == nil {
		libx.Err(c, http.StatusBadRequest, "用户已在群聊中", nil)
		return
	}

	// 加入群聊
	member := group_entity.GroupMember{GroupID: req.GroupID, UserID: userID, Role: "member", JoinedAt: time.Now()}
	if err := dbx.DB.Create(&member).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "加入群聊失败", err)
		return
	}

	libx.Ok(c, "加入群聊成功", nil)
}

// InviteToGroup 邀请成员
func InviteToGroup(c *gin.Context) {
	var req group_dto.InviteToGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	member := group_entity.GroupMember{GroupID: req.GroupID, UserID: req.UserID, Role: "member", JoinedAt: time.Now()}
	if err := dbx.DB.Create(&member).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "邀请失败", err)
		return
	}

	libx.Ok(c, "邀请成功", nil)
}

// RemoveFromGroup 移除群成员
func RemoveFromGroup(c *gin.Context) {
	var req group_dto.RemoveFromGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	if err := dbx.DB.Where("group_id = ? AND user_id = ?", req.GroupID, req.UserID).Delete(&group_entity.GroupMember{}).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "移除失败", err)
		return
	}

	libx.Ok(c, "移除成功", nil)
}

// SetAdmin 设置管理员
func SetAdmin(c *gin.Context) {
	var req group_dto.SetAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	if err := dbx.DB.Model(&group_entity.GroupMember{}).
		Where("group_id = ? AND user_id = ?", req.GroupID, req.UserID).
		Update("role", "admin").Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "设置管理员失败", err)
		return
	}

	libx.Ok(c, "管理员设置成功", nil)
}

// DisbandGroup 解散群聊
func DisbandGroup(c *gin.Context) {
	var req group_dto.DisbandGroupRequest

	// 解析 JSON 参数
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 确保 req.GroupID 存在并有效
	if req.GroupID == 0 {
		libx.Err(c, http.StatusBadRequest, "群组ID不能为空", nil)
		return
	}

	// 删除群组
	if err := dbx.DB.Where("id = ?", req.GroupID).Delete(&group_entity.Group{}).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "解散群聊失败", err)
		return
	}

	// 删除所有群成员
	if err := dbx.DB.Where("group_id = ?", req.GroupID).Delete(&group_entity.GroupMember{}).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "删除群成员失败", err)
		return
	}

	libx.Ok(c, "群聊已解散", nil)
}

//// UpdateGroupAnnouncement 更新群公告
//func UpdateGroupAnnouncement(c *gin.Context) {
//	var req group_dto.UpdateGroupAnnouncementRequest
//	if err := c.ShouldBindJSON(&req); err != nil {
//		libx.Err(c, http.StatusBadRequest, "参数错误", err)
//		return
//	}
//
//	if err := dbx.DB.Model(&group_entity.Group{}).
//		Where("id = ?", req.GroupID).
//		Update("announcement", req.Announcement).Error; err != nil {
//		libx.Err(c, http.StatusInternalServerError, "更新公告失败", err)
//		return
//	}
//
//	libx.Ok(c, "公告更新成功", nil)
//}

// GetGroupInfo 获取群信息
func GetGroupInfo(c *gin.Context) {
	groupIDStr := c.Param("id")
	groupID, err := strconv.ParseUint(groupIDStr, 10, 64)
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "无效的群组ID", err)
		return
	}

	var group group_entity.Group
	if err := dbx.DB.Where("id = ?", groupID).First(&group).Error; err != nil {
		libx.Err(c, http.StatusNotFound, "群组不存在", err)
		return
	}

	var members []group_entity.GroupMember
	if err := dbx.DB.Where("group_id = ?", groupID).Find(&members).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取群成员失败", err)
		return
	}

	libx.Ok(c, "获取成功", gin.H{"group": group, "members": members})
}

// SearchGroup 通过群号搜索群聊
func SearchGroup(c *gin.Context) {
	groupIDStr := c.Query("id")
	groupID, err := strconv.ParseUint(groupIDStr, 10, 64)
	if err != nil {
		libx.Err(c, http.StatusBadRequest, "无效的群号", err)
		return
	}

	var group group_entity.Group
	if err := dbx.DB.Where("id = ?", groupID).First(&group).Error; err != nil {
		libx.Err(c, http.StatusNotFound, "群聊不存在", err)
		return
	}

	libx.Ok(c, "查询成功", gin.H{"group": group})
}
