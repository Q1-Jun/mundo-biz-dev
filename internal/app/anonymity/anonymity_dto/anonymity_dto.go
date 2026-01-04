package anonymity_dto

import "mime/multipart"

type AnonymityRequest struct {
	File *multipart.FileHeader `form:"file" binding:"required"`
}
