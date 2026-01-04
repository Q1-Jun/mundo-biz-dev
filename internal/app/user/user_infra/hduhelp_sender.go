package user_infra

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_dto"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_entity"
	"log"
)

func FetchStudentInfo(c *gin.Context, hzToken string) (user_dto.StaffInfoRcv, error) {
	// 4. 获取学生信息
	var personInfoResp user_dto.StaffInfoRcv
	client := resty.New()
	rcvJson, err := client.R().
		SetHeader("Authorization", "token "+hzToken).
		Get("https://api.hduhelp.com/salmon_base/person/info")
	if err != nil {
		log.Println("HduHelpLoginCallback: ", err)
		libx.Err(c, 500, "获取学生信息失败", err)
		return user_dto.StaffInfoRcv{}, nil
	}
	err = json.Unmarshal(rcvJson.Body(), &personInfoResp)
	if err != nil {
		log.Println("HduHelpLoginCallback: ", err)
		libx.Err(c, 500, "获取学生信息失败", err)
		return user_dto.StaffInfoRcv{}, nil
	}

	log.Println("info: ", personInfoResp)
	return personInfoResp, err
}

func FetchHduHelpToken(c *gin.Context, input user_dto.HduHelpLoginCallbackInput) (user_dto.HduHelpGetOauthTokenResp, error) {
	var err error
	var send user_dto.HduHelpGetOauthTokenSend
	var resp user_dto.HduHelpGetOauthTokenResp
	send.ClientID = user_entity.ClientID
	send.ClientSecret = user_entity.ClientSecret
	send.GrantType = "authorization_code"
	send.Code = input.Code
	send.State = input.State
	//log.Println("send: ", send)
	client := resty.New()
	// 3. 获取token
	rcvJson, err := client.R().
		SetQueryParams(map[string]string{
			"client_id":     send.ClientID,
			"client_secret": send.ClientSecret,
			"grant_type":    send.GrantType,
			"code":          send.Code,
			"state":         send.State,
		}).
		Get("https://api.hduhelp.com/oauth/token")
	// 打印发送的请求
	//log.Println("send: ", rcvJson.Request)

	err = json.Unmarshal(rcvJson.Body(), &resp)
	if err != nil {
		log.Println("HduHelpLoginCallback: ", err)
		libx.Err(c, 500, "获取token失败", err)
		return user_dto.HduHelpGetOauthTokenResp{}, nil
	}
	//log.Println("resp: ", resp)

	if resp.Error != 0 {
		libx.Err(c, 500, "获取token失败", nil)
		return user_dto.HduHelpGetOauthTokenResp{}, nil
	}
	log.Println("resp: ", resp)
	return resp, err
}
