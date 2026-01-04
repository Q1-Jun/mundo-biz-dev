package invite_code_handler

import (
	"crypto/rand"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/invite_code/invite_code_dto"
	"github.com/yuuki798/TimerMe3/internal/app/invite_code/invite_code_entity"
	"gorm.io/gorm"
	"net/http"
)

func Getinvitecode(c *gin.Context) {
	// 获取当前用户名和UID
	username := libx.GetUsername(c)
	uid := libx.Uid(c)

	// 检查当前用户已有的邀请码数量
	var count int64
	dbx.DB.Model(&invite_code_entity.InviteCode{}).Where("uid = ?", uid).Count(&count)
	if count >= 3 { // 假设上限为3个邀请码
		libx.Fail(c, "已达到邀请码数量上限", nil)
		return
	}

	// 生成邀请码
	var code string
	var err error
	for {
		code, err = GenerateCode()
		if err != nil {
			libx.Fail(c, "生成邀请码失败", nil)
			return
		}

		// 检查生成的邀请码是否已存在
		var codeCount int64
		dbx.DB.Model(&invite_code_entity.InviteCode{}).Where("code = ?", code).Count(&codeCount)
		if codeCount == 0 {
			// 如果邀请码不存在，则跳出循环
			break
		}
		// 如果邀请码已存在，循环将继续生成新的邀请码
	}

	// 存储邀请码
	err = SaveCode(code, username, uid)
	if err != nil {
		libx.Fail(c, "保存邀请码失败", nil)
		return
	}

	// 获取已邀请人数
	invitedCount, err := GetInvitedCount(code)
	if err != nil {
		libx.Fail(c, "获取已邀请人数失败", nil)
		return
	}

	libx.Ok(c, "success", gin.H{
		"Creater name":          username,
		"Creater uid":           uid,
		"Generated invite code": code,
		"Invited count":         invitedCount,
	})
}

func Increaseinvitecode(c *gin.Context) {
	var err error
	var req invite_code_dto.GetInviteReq
	if err = c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 检查邀请码是否存在，并验证name是否匹配
	var inviteCode invite_code_entity.InviteCode
	if err := dbx.DB.First(&inviteCode, "code = ? AND creater = ?", req.Code, req.Name).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			libx.Fail(c, "邀请码输入错误，或无效过期的邀请码", nil)
		} else {
			libx.Fail(c, "数据库异常", err)
		}
		return
	}

	// 增加邀请码的使用次数
	if err := IncrementInvitedCount(req.Code); err != nil {
		libx.Fail(c, "增加邀请码的使用次数失败", nil)
		return
	}

	libx.Ok(c, "邀请成功", nil)
}

func GetAllinvitecode(c *gin.Context) {
	var err error
	var req invite_code_dto.GetAllReq
	if err = c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	var inviteCodes []invite_code_entity.InviteCode
	if err := dbx.DB.Where("creater = ?", req.Name).Find(&inviteCodes).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			libx.Ok(c, "未找到该用户的邀请码", nil)
		} else {
			libx.Fail(c, "数据库异常", err)
		}
		return
	}

	libx.Ok(c, "获取成功", gin.H{
		"Invite codes": inviteCodes,
	})
}

// DeleteInviteCode 删除指定的邀请码
func DeleteInviteCode(c *gin.Context) {
	var err error
	var req invite_code_dto.DeleteInviteReq
	if err = c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "参数错误", err)
		return
	}

	// 检查邀请码是否存在
	var inviteCode invite_code_entity.InviteCode
	if err := dbx.DB.First(&inviteCode, "code = ?", req.Code).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			libx.Fail(c, "邀请码不存在", nil)
		} else {
			libx.Fail(c, "数据库异常", err)
		}
		return
	}

	// 删除邀请码
	if err := dbx.DB.Delete(&inviteCode).Error; err != nil {
		libx.Fail(c, "删除邀请码失败", err)
		return
	}

	libx.Ok(c, "邀请码删除成功", nil)
}

const (
	codeLength = 8
)

// IncrementInvitedCount 增加邀请码的使用次数
func IncrementInvitedCount(code string) error {
	return dbx.DB.Model(&invite_code_entity.InviteCode{}).Where("code = ?", code).
		Update("invited_count", gorm.Expr("invited_count + ?", 1)).Error
}

// GenerateCode 生成一个随机邀请码
func GenerateCode() (string, error) {
	bytes := make([]byte, codeLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	// 将随机字节转换为字符串，确保它们是URL安全的
	for i, b := range bytes {
		bytes[i] = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"[b%62]
	}

	return string(bytes), nil
}

// StoreCode 在内存中存储邀请码和其使用次数
var storedCodes = make(map[string]int)

// SaveCode 保存生成的邀请码和用户名到数据库
func SaveCode(code string, username string, uid uint) error {
	// 在保存之前检查邀请码是否已存在
	var count int64
	dbx.DB.Model(&invite_code_entity.InviteCode{}).Where("code = ?", code).Count(&count)
	if count > 0 {
		return fmt.Errorf("邀请码已存在")
	}

	inviteCode := invite_code_entity.InviteCode{Creater: username, Code: code, Uid: uid}
	return dbx.DB.Create(&inviteCode).Error
}

// GetInvitedCount 获取已邀请人数
func GetInvitedCount(code string) (int, error) {
	var inviteCode invite_code_entity.InviteCode
	if err := dbx.DB.First(&inviteCode, "code = ?", code).Error; err != nil {
		return 0, err
	}
	return inviteCode.InvitedCount, nil
}
