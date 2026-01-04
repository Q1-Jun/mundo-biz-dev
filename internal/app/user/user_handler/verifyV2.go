package user_handler

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/ginx/rdsx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_dto"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_entity"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"time"
)

// 额外要加上直接设置密码功能
func VerifyEmailV2(c *gin.Context) {

	var err error
	//email := c.Query("email")
	//token := c.Query("token")
	//email := c.Query("email")
	var req user_dto.RegisterVerifyInput
	if err = c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, http.StatusBadRequest, "不合法的输入", err)
		return
	}

	if req.Email == " " {
		libx.Err(c, http.StatusBadRequest, "邮箱不能为空", nil)
		return
	}

	if req.Token == " " {
		libx.Err(c, http.StatusBadRequest, "验证令牌不能为空", nil)
		return
	}

	if req.Password == " " {
		libx.Err(c, http.StatusBadRequest, "密码不能为空", nil)
		return
	}

	getString, b := rdsx.Cache.GetString("/register/email/" + req.Email)
	if !b {
		libx.Err(c, http.StatusBadRequest, "无效或过期的验证令牌", nil)
		return
	}

	type registerInfo struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Token    string `json:"token"`
	}
	var info registerInfo
	err = json.Unmarshal([]byte(getString), &info)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "无法解析缓存数据", err)
		return
	}

	if info.Token != req.Token {
		libx.Err(c, http.StatusBadRequest, "无效或过期的验证令牌", nil)
		return
	}

	//var verification user_entity.EmailVerification
	//
	//if err := dbx.DB.Where("token = ? AND expires_at > ?", token, time.Now()).First(&verification).Error; err != nil {
	//	// 说明校验失败，删除Valid为false的用户
	//	if verification.UserID != 0 {
	//		dbx.DB.Where("valid = ? and user_id=?", false, verification.UserID).Delete(&user_entity.MundoUser{})
	//		dbx.DB.Where("user_id=?", verification.UserID).Delete(&user_entity.EmailVerification{})
	//	}
	//	libx.Err(c, http.StatusBadRequest, "无效或过期的验证令牌", err)
	//	return
	//}
	var userEntity user_entity.MundoUser
	//if err := dbx.DB.Where("id = ?", verification.UserID).First(&userEntity).Error; err != nil {
	//	libx.Err(c, http.StatusInternalServerError, "用户不存在", err)
	//	return
	//}
	userEntity.Valid = true
	userEntity.Email = info.Email
	userEntity.Username = info.Username
	userEntity.LastLogin = time.Now()
	userEntity.Role = "user"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "密码哈希失败", err)
		return
	}
	userEntity.PasswordHash = string(hashedPassword)

	if err = dbx.DB.Save(&userEntity).Error; err != nil {
		libx.Err(c, http.StatusInternalServerError, "用户创建失败", err)
		return
	}
	rdsx.Cache.Del("/register/email/" + req.Email)

	libx.Ok(c, "用户创建成功", user_dto.RegisterVerifyOutput{
		Email:    userEntity.Email,
		Username: userEntity.Username,
		Valid:    userEntity.Valid,
	})
}
