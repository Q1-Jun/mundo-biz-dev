package sealos_dto

type DownloadFilesReq struct {
	FileId uint `json:"file_id" form:"file_id"` // 只需要文件ID即可
}
