package cloud_disk_dto

type AddFileReq struct {
	Name     string `json:"name" form:"name"`
	FolderId uint   `json:"folder_id" form:"folder_id"`
}
type UpdateFileReq struct {
	Id   uint   `json:"id"`
	Name string `json:"name"`
}

type DeleteFileReq struct {
	Id uint `json:"id"`
}
