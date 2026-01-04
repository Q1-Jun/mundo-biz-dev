package cloud_disk_dto

type SearchFolderAndFileReq struct {
	Keyword string `json:"keyword"`
	Type    string `json:"type"`
	Page    uint   `json:"page,omitempty"`
}

type FileAndFolderSearchResp struct {
	Folders []struct {
		Id             uint   `json:"id"`
		Name           string `json:"name"`
		ParentFolderId uint   `json:"parent_folder_id"`
		Path           string `json:"path"`
	} `json:"folders"`
	Files []struct {
		Id       uint   `json:"id"`
		Name     string `json:"name"`
		FolderId uint   `json:"folder_id"`
		Path     string `json:"path"`
	} `json:"files"`
	Page struct {
		Total   uint `json:"total"`
		Current uint `json:"current"`
	} `json:"page"`
}
