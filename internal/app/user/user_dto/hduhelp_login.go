package user_dto

import "time"

type HduHelpLoginCallbackInput struct {
	Code  string `json:"code" form:"code"`
	State string `json:"state" form:"state"`
	Email string `json:"email,omitempty" `
}

type HduHelpGetOauthTokenSend struct {
	// AuthRequest 是用于存储授权请求参数的结构体
	ClientID     string `json:"client_id" validate:"required"`     // 分配给应用的 ClientID
	ClientSecret string `json:"client_secret" validate:"required"` // 分配给应用的 ClientSecret
	GrantType    string `json:"grant_type" validate:"required"`    // 固定值：authorization_code
	Code         string `json:"code" validate:"required"`          // 授权流程返回的 code 参数
	State        string `json:"state" validate:"required"`         // 初始授权请求时传入的 state 参数
}

type HduHelpGetOauthTokenResp struct {
	Error int    `json:"error"` // 错误码，0 表示成功
	Msg   string `json:"msg"`   // 响应信息

	Data struct {
		AccessToken        string `json:"access_token"`         // 访问令牌
		AccessTokenExpire  int64  `json:"access_token_expire"`  // 访问令牌过期时间（时间戳）
		RefreshToken       string `json:"refresh_token"`        // 刷新令牌
		RefreshTokenExpire int64  `json:"refresh_token_expire"` // 刷新令牌过期时间（时间戳）
		StaffID            string `json:"staff_id"`             // 员工 ID
		StaffName          string `json:"staff_name"`           // 员工姓名
		StaffType          string `json:"staff_type"`           // 员工类型
		UserID             string `json:"user_id"`              // 用户 ID
	} `json:"data"` // 响应的核心数据

	Cache bool `json:"cache"` // 是否使用缓存
}

// Response 表示整个响应的结构
type StaffInfoRcv struct {
	Error int       `json:"error"` // 错误码，0 表示成功
	Data  StaffInfo `json:"data"`  // 数据部分
	Msg   string    `json:"msg"`   // 响应信息
	Cache bool      `json:"cache"` // 是否使用缓存
}

// Data 表示具体的用户数据结构
type StaffInfo struct {
	StaffID    string `json:"staffId"`    // 学号
	StaffName  string `json:"staffName"`  // 姓名
	StaffState string `json:"staffState"` // 在校状态
	StaffType  string `json:"staffType"`  // 学生类型 (1: 本科生, 2: 教师, 3: 研究生)
	UnitCode   string `json:"unitCode"`   // 学院代码
	Grade      string `json:"grade"`      // 年级
}

type UserProfileResp struct {
	Username       string    `json:"username" gorm:"unique;not null"`
	Email          string    `json:"email" `
	Phone          string    `json:"phone,omitempty"`
	Role           string    `json:"role"` //admin 和 user
	DateOfBirth    time.Time `json:"date_of_birth,omitempty"`
	ProfilePicture string    `json:"profile_picture,omitempty"` // 用户头像
	LastLogin      time.Time `json:"last_login,omitempty"`
	Valid          bool      `json:"valid,omitempty"` // 用户是否有效
	Gender         string    `json:"gender,omitempty"`
	Bio            string    `json:"bio,omitempty"`
	Tags           string    `json:"tags,omitempty"`

	School      string `json:"school,omitempty"`
	StudentId   string `json:"student_id,omitempty"`
	StudentName string `json:"student_name,omitempty"`
	StuffType   string `json:"stuff_type,omitempty"`
	StuffState  string `json:"stuff_state,omitempty"`
	UnitCode    string `json:"unit_code,omitempty"`

	WechatOpenId string `json:"wechat_open_id,omitempty"`
	WechatName   string `json:"wechat_name,omitempty"`

	Token string `json:"token"`
}
