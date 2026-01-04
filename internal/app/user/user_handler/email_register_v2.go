package user_handler

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/ginx/rdsx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_dto"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_entity"
	"gopkg.in/gomail.v2"
	"log"
	"net/http"
	"time"
)

func EmailRegisterV2(c *gin.Context) {
	// 使用redis做记录并且发送到邮箱。一小时内有效
	var err error
	var registerInput user_dto.RegisterInputV2
	if err = c.ShouldBindJSON(&registerInput); err != nil {
		libx.Err(c, http.StatusBadRequest, "不合法的输入", nil)
		return
	}

	if registerInput.Username == "" {
		libx.Err(c, http.StatusBadRequest, "用户名不能为空", nil)
		return
	}

	if registerInput.Email == "" {
		libx.Err(c, http.StatusBadRequest, "邮箱不能为空", nil)
		return
	}

	var existingUser user_entity.MundoUser

	err = dbx.DB.Where("username = ?", registerInput.Username).First(&existingUser).Error
	if err == nil {
		libx.Registered(c, "用户名已被注册")
		return
	}

	err = dbx.DB.Where("email = ?", registerInput.Email).First(&existingUser).Error
	if err == nil {
		libx.Registered(c, "邮箱已被注册")
		return
	}

	if !isValidEmail(registerInput.Email) {
		libx.Err(c, http.StatusBadRequest, "不合法的邮箱格式", nil)
		return
	}

	SendVerifyLinkToEmail(c, err, registerInput)
	libx.Ok(c, "验证邮件已发送，请查收")
}

func SendVerifyLinkToEmail(c *gin.Context, err error, registerInput user_dto.RegisterInputV2) {
	// 生成验证令牌并保存到redis
	token, err := generateVerificationToken()
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "生成验证令牌失败", err)
		return
	}

	RegisterInfo := struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Token    string `json:"token"`
	}{
		Email:    registerInput.Email,
		Username: registerInput.Username,
		Token:    token,
	}
	registerInfoJSON, err := json.Marshal(RegisterInfo)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "序列化注册信息失败", err)
		return
	}

	// 检查redis中是否已经存在该邮箱的验证令牌
	if rdsx.Cache.Exists("/mundo/register/email/" + registerInput.Email) {
		libx.Err(c, http.StatusInternalServerError, "验证令牌已存在", nil)
		return
	}

	// 保存到redis
	//Set(Key string, value any, expireDuration time.Duration) error
	err = rdsx.Cache.Set("/mundo/register/email/"+registerInput.Email, registerInfoJSON, 1*time.Hour)
	if err != nil {
		libx.Err(c, http.StatusInternalServerError, "保存验证令牌失败", err)
		return
	}

	// 发送邮件
	err = sendVerificationEmailV2(registerInput.Username, registerInput.Email, token)
	if err != nil {
		rdsx.Cache.Del("/mundo/register/email/" + registerInput.Email)
		libx.Err(c, http.StatusInternalServerError, "发送验证邮件失败", err)
		return
	}
}

func sendVerificationEmailV2(username string, email, token string) error {

	// 定义SMTP服务器信息
	smtpHost := "smtp.qq.com"
	smtpPort := 465 // 使用465端口
	senderEmail := "1195396626@qq.com"
	senderPassword := "izsyvpvqegeyjaia" // QQ邮箱授权码

	// 打印发送邮件前的基本信息
	log.Printf("Starting to send verification email to: %s ", email)
	log.Printf("SMTP Host: %s, SMTP Port: %d, Sender Email: %s", smtpHost, smtpPort, senderEmail)

	// 获取用户信息
	//var newUser user_entity.MundoUser
	//err2 := dbx.DB.Where("id = ?", userID).First(&newUser).Error
	//if err2 != nil {
	//	log.Printf("Error retrieving user with ID %d: %v", userID, err2)
	//	return fmt.Errorf("failed to get user: %w", err2)
	//}
	//username := newUser.Username

	// 构建验证链接
	//verificationLink := fmt.Sprintf("https://altar-echo.top/api/verify?token=%s", token)
	//verificationLink := fmt.Sprintf("https://127.0.0.1:5173/register/verify/v2")
	verificationLink := fmt.Sprintf("https://127.0.0.1:5173/register/verify/v2?token=%s", token)
	subject := "【mundo】尊敬的用户" + username + "， 请验证您的邮箱"
	// HTML 邮件正文内容
	body := fmt.Sprintf(`
	<!DOCTYPE html>
	<html lang="zh-CN">
	<head>
		<meta charset="UTF-8">
		<meta name="viewport" content="width=device-width, initial-scale=1.0">
		<title>%s</title>
		<style>
			body {
				font-family: Arial, sans-serif;
				background-color: #000000;
				margin: 0;
				padding: 0;
				color: #ffffff;
			}
			.email-container {
				max-width: 600px;
				margin: 20px auto;
				background-color: #1a1a1a;
				border-radius: 8px;
				overflow: hidden;
			}
			.email-header {
				background-color: #333333;
				color: #ffffff;
				padding: 20px;
				text-align: center;
			}
			.email-body {
				padding: 20px;
			}
			.email-footer {
				background-color: #333333;
				color: #888888;
				text-align: center;
				padding: 10px;
				font-size: 12px;
			}
			a {
				color: #2984ef;
				text-decoration: none;
			}
		</style>
	</head>
	<body>
		<div class="email-container">
			<div class="email-header">
				<h1>%s</h1>
			</div>
			<div class="email-body">
				<p>尊敬的用户：</p>
				<p>您的邮箱被用于在 mundo 上注册了一个新账号，请验证您的邮箱。</p>
				<p>请点击以下链接以继续完成注册：</p>
				<p><a href="%s">%s</a></p>
			</div>
			<div class="email-footer">
				&copy; 2024 未央学社mundo研发团队。保留所有权利。
			</div>
		</div>
	</body>
	</html>
	`, subject, subject, verificationLink, verificationLink)

	// 设置邮件信息
	m := gomail.NewMessage()
	m.SetHeader("From", senderEmail)
	m.SetHeader("To", email)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	// 打印邮件内容，确保内容格式无误
	//log.Printf("Email subject: %s", subject)
	//log.Printf("Email body: %s", body)
	log.Printf("Verification link: %s", verificationLink)

	// 设置SMTP的认证信息
	d := gomail.NewDialer(smtpHost, smtpPort, senderEmail, senderPassword)
	d.SSL = true // 启用SSL

	// 捕捉连接SMTP时的详细错误信息
	//log.Println("Starting email send process...")
	if err := d.DialAndSend(m); err != nil {
		// 直接打印错误信息
		log.Printf("Failed to send email: %v", err)
		return fmt.Errorf("failed to send email: %w", err)
	}

	// 邮件发送成功日志
	log.Printf("Email successfully sent to %s", email)
	return nil
}
