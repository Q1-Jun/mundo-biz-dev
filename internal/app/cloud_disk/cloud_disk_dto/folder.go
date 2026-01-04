package cloud_disk_dto

type AddFolderReq struct {
	Name           string `json:"name"`
	ParentFolderId uint   `json:"parent_folder_id"`
}
type GetSonFoldersReq struct {
	Id uint `json:"id" form:"id"`
}
type UpdateFolderReq struct {
	Id   uint   `json:"id"`
	Name string `json:"name"`
}
type DeleteFolderReq struct {
	Id uint `json:"id"`
}
