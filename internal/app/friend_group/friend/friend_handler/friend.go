package friend_handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/friend/friend_dto"
	"github.com/yuuki798/TimerMe3/internal/app/friend_group/friend/friend_entity"
	"gorm.io/gorm"
	"net/http"
)

// AddFriend发送好友请求，这个函数有点bug，自己不能和自己发好友请求，至少是不同的id
func AddFriend(c *gin.Context) {
	var req friend_dto.AddFriendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	userID := libx.Uid(c)

	// 防止自己发请求给自己
	if userID == req.FriendID {
		libx.Err(c, http.StatusBadRequest, "不能给自己发送好友请求", nil)
		return
	}

	var existingFriend friend_entity.Friend
	if err := dbx.DB.Where("(user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)", userID, req.FriendID, req.FriendID, userID).First(&existingFriend).Error; err == nil {
		// 如果返回了结果，表示已经是好友了
		libx.Err(c, http.StatusBadRequest, "你们已经是好友了", nil)
		return
	}

	friendRequest := friend_entity.FriendRequest{
		SenderID:   userID,
		ReceiverID: req.FriendID,
		Status:     0, //代表待处理
	}

	if err := dbx.DB.Create(&friendRequest).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "发送好友请求失败", err)
		return
	}

	libx.Ok(c, "好友请求已发送", nil)

}

// HandleFriendRequest 处理好友请求（接受/拒绝）
func HandleFriendRequest(c *gin.Context) {
	var req friend_dto.HandleFriendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	userID := libx.Uid(c)
	dbx.DB.Transaction(func(tx *gorm.DB) error {
		// 更新好友请求状态
		if err := tx.Model(&friend_entity.FriendRequest{}).
			Where("sender_id = ? AND receiver_id = ?", req.FriendID, userID).
			Update("status", req.Status).Error; err != nil {
			return err
		}

		// 如果接受请求，创建好友关系
		if req.Status == 1 {
			friend := friend_entity.Friend{UserID: userID, FriendID: req.FriendID, Status: 1}
			if err := tx.Create(&friend).Error; err != nil {
				return err
			}
		} else if req.Status == 2 {
			//拒绝接受请求，把请求记录删除
			if err := tx.Where("sender_id = ? AND receiver_id = ?", req.FriendID, userID).Delete(&friend_entity.FriendRequest{}).Error; err != nil {
				return err
			}
		}
		return nil
	})

	libx.Ok(c, "好友请求已处理", nil)

}

// DeleteFriend 删除好友（同时删除聊天记录）
func DeleteFriend(c *gin.Context) {
	var req friend_dto.DeleteFriendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	userID := libx.Uid(c)
	dbx.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND friend_id = ?", userID, req.FriendID).Delete(&friend_entity.Friend{}).Error; err != nil {
			return err
		}
		//// 同时删除聊天记录（假设有 chat_messages 表）
		//if err := tx.Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)", userID, req.FriendID, req.FriendID, userID).Delete(&friend_entity.ChatMessage{}).Error; err != nil {
		//	return err
		//}
		return nil
	})

	libx.Ok(c, "好友已删除", nil)

}

// GetFriends 获取好友列表
func GetFriends(c *gin.Context) {
	var friends []friend_entity.Friend
	userID := libx.Uid(c)

	if err := dbx.DB.Where("user_id = ? AND status = 1", userID).Find(&friends).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "获取好友列表失败", err)
		return
	}

	// 去除重复的好友（即避免同一对好友出现两次）
	uniqueFriends := make(map[uint]friend_entity.Friend)
	for _, friend := range friends {
		// 以小的 userID 为主，避免出现反向记录
		if friend.UserID < friend.FriendID {
			uniqueFriends[friend.FriendID] = friend
		} else {
			uniqueFriends[friend.UserID] = friend
		}
	}

	var response []friend_dto.FriendResponse
	for _, friend := range friends {
		response = append(response, friend_dto.FriendResponse{
			Username: friend.Username,
			UserID:   friend.UserID,
			FriendID: friend.FriendID,
			Status:   friend.Status,
		})
	}

	libx.Ok(c, "好友列表获取成功", gin.H{"friends": response})

}
