package download_dto

type DownloadFilesReq struct {
	Name     string `json:"name"`
	FolderId uint   `json:"folder_id" form:"folder_id"`
}
