package libx

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"github.com/yuuki798/TimerMe3/core/miniox2"
	"net/http"
	"strings"
	"time"
)

func UploadAvatar2Minio(c *gin.Context, avatar string, avatarData []byte, uidString string) (string, error) {
	if !(viper.IsSet("minio.endpoint") && viper.IsSet("minio.accessKeyID") && viper.IsSet("minio.secretAccessKey")) && !viper.IsSet("minio.useSSL") {
		Err(c, http.StatusInternalServerError, "Minio 配置未设置", nil)
		return "", nil
	}

	enpoint := viper.GetString("minio.endpoint")
	accessKey := viper.GetString("minio.accessKeyID")
	secretKey := viper.GetString("minio.secretAccessKey")
	useSSL := viper.GetBool("minio.useSSL")
	client, err := miniox2.NewMinioClient(enpoint, accessKey, secretKey, useSSL)
	if err != nil {
		Err(c, http.StatusInternalServerError, "Minio 客户端初始化失败", err)
		return "", err
	}
	//log.Println(enpoint, accessKey, secretKey, useSSL)
	// 根据avatar字段判断图片格式
	contentType := "image/jpeg" // 默认为jpg
	if strings.HasSuffix(avatar, ".png") {
		contentType = "image/png"
	} else if strings.HasSuffix(avatar, ".jpg") || strings.HasSuffix(avatar, ".jpeg") {
		contentType = "image/jpeg"
	} else if strings.HasSuffix(avatar, ".gif") {
		contentType = "image/gif"
	} else if strings.HasSuffix(avatar, ".webp") {
		contentType = "image/webp"
	} else if strings.HasSuffix(avatar, ".bmp") {
		contentType = "image/bmp"
	}
	exists, _ := client.FileExists("gmpplimb-tmp-avatar", uidString+"_"+avatar)
	if !exists {
		err = client.UploadBlobDirect("gmpplimb-tmp-avatar", uidString+"_"+avatar, avatarData, contentType)
		if err != nil {
			Err(c, http.StatusInternalServerError, "上传头像到 Minio 失败", err)
			return "", err
		}
	}

	avatarUrl, err := client.PresignedGetObject("gmpplimb-tmp-avatar", uidString+"_"+avatar, time.Hour*24)
	if err != nil {
		Err(c, http.StatusInternalServerError, "获取头像预签名 URL 失败", err)
		return "", err
	}
	return avatarUrl, nil
}
