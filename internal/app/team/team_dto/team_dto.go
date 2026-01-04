package team_dto

type CreateTeamReq struct {
	Name         string `json:"name"`
	NowNumber    int    `json:"now_number"`
	Number       int    `json:"number"`
	Introduction string `json:"introduction"`
	Require      string `json:"require"`
	Contact      string `json:"contact"`
}

type UpdateTeamReq struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Number       int    `json:"number"`
	Introduction string `json:"introduction"`
	Require      string `json:"require"`
	Contact      string `json:"contact"`
	NowNumber    int    `json:"now_number"`
}

type DeleteTeamReq struct {
	ID uint `json:"id"`
}

type ApplyReq struct {
	ID     uint   `json:"id"`
	Reason string `json:"reason"` // 申请理由
	//Introduction string `json:"introduction"`
}
type AcceptApplyReq struct {
	ID     uint `json:"id"`
	Accept bool `json:"accept"` // 是否接受
}

type Read struct {
	ID uint `json:"id"`
}
