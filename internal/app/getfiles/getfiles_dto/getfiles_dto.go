package getfiles_dto

type GetFoldersReq struct {
	Id         uint   `json:"id" form:"id"`
	Page       int    `json:"page" form:"page"`
	PageSize   int    `json:"page_size" form:"page_size"`
	SortBy     string `json:"sortby" form:"sortby"`
	SearchText string `json:"search_text" form:"search_text"`
}
