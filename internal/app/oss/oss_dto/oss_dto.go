package oss_dto

type DownloadRequest struct {
	FileName string `json:"fileName"`
}

type DeleteRequest struct {
	FileName string `json:"filename"`
}
