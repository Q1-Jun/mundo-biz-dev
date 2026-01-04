package information_dto

import (
	"encoding/json"
)

type RequestData struct {
	ID        string `json:"id"`
	Key       string `json:"key"`
	Type      string `json:"type"`
	Timestamp int64  `json:"timestamp"`
	Page      int    `json:"page"`
}

type Request struct {
	Data RequestData `json:"data"`
	Sign string      `json:"sign"`
	//AppID string      `json:"appId"`
}

type Response struct {
	Code    int             `json:"code"`
	Msg     string          `json:"msg"`
	Sign    string          `json:"sign"`
	SignArr RequestData     `json:"sign_arr"`
	Key     string          `json:"key"`
	Result  json.RawMessage `json:"result"`
}
