package invite_code_dto

type GetInviteReq struct {
	Name string
	Code string
}

type GetAllReq struct {
	Name string
}

type DeleteInviteReq struct {
	Code string `json:"code" binding:"required"` // 邀请码
}
