package information_handler

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/information/information_dto"
	"github.com/yuuki798/TimerMe3/internal/app/information/information_entity"
)

const (
	appId         = "HDU1671F0647CE8D3"
	privateKeyPEM = `-----BEGIN PRIVATE KEY-----
MIIEvwIBADANBgkqhkiG9w0BAQEFAASCBKkwggSlAgEAAoIBAQCNGPZfuME5gudgPZ3/0JGm+MwT0gp8m4/uDaNUvcyciXsFbomr3EbWVCol5ozStHY0Bwg8hb7KA5zgWEIeXoMmCfXGL7hLlhzRrD2lsuQ4XoEK8xAeUn7D6JlQ2a1MW5c1lHbGvDDHnZTCBR2mNU7b1MH+SrltbgQPDVNHmatfOvQrHw/OCfoNsGZ7ccuWExWkyjnxFBOgOsJaLgA1qGLHGynl5VID1iWBKjNKDfycjb+/MZmReQ/W3NNUihqq4P+S2u/Oz68gAjPNYHFCa+545IDAC37doH/XC99TrCNrCvdXTmnPuQfd4MJxZ0SjM4wFGBN7uPuGHURlDL4Xmf9xAgMBAAECggEBAIpZsLL5URXYYpF+uZ8t3rOvf0PsD3ZRfta4LrAYDzpqn+MamQmYSyk7i7xwDSNJ6iFnx864gfRJiJh+Ug6/M6+n0oNLJVWQUp/RWP1RpPAU0klvPh3NXBkyyKp7Vq7pnCHgenqx6s7AmC2KoKDp4nIxcyqqEJnZZ0dvFHq/lkcf7bUmT9Ajb0MJ87BNtUyiNkdnrj229ZFc1MVO0pO57UzOksiOygCn0rqfN/Yosjg7mElSguMs6CJU1A3a6xHeGyBfeXxCW9x5l133zIPY9kRGgTr169/r1Uzp2tAC+6wQ2SdebN8FUTSk4hILAkqXa1ZX8Ty0hJVpFF2ohuU1dzUCgYEAvtzRdi0CcWnDaCaDFl88794v7ddgvoAal6oSQwpn+cAoaYRhUGu/P2broCZclplnZT641PXwcJPQcULxYTjRIygotY3W9+BbkSrToZ3O+lg3Tgbco3133UA+szLoQhZV6N3zYHTulaRHA/81ZP+WKFZEOFJrNJ9FGhZ/PyIgNQcCgYEAvUBL0cxT7r33ec+pkD1YC9G1p7WPYs/4j0sHuqAIiLYDyqiSU1nVAIVgMPtyS1hoKLmktkJi1Lwhd7GduWwpTBt9IvpP9J99gfU+gCL84cgRG9GkhpYGM+Co3ZOtZrDad5OZKIKDFppRWi/uxyL7BRPi5X0XUmawOZwHeOeWQccCgYEAhbzxQN91EMdNV1N1E14Usvd7misK7TGScKeJOFS4WradGqLaFaIKVoDlpkh7JEPFwZnbpc3Xdur8agDAZqGLWhkvvVfwQ6yAPQ5HUL3lZGIgDpqcTCsErJHx3VtUh8pi1FOB0Brfexerc0+GuIinTQh1sQl/eVYI86jD7Rcafk0CgYASjbAhNE/yMuuFJKex/WGZXwjZFUKmZE8w9SEf2bqcdIOwpZAa3c61C15fzvbojhVAENsmByIbSwpY6q/U0tbFoFhHSpT2HYC3ceybsVJrbCrJOGdRznlzMo47ktPIIoR4fp7gStNBLwXUuqhFG5fSap2u8/GKYYjbTQGqh8HCVwKBgQCJbSfJfTccaJoQNcPHVEkfbGP87WufyUKPUdFS5VyM747d6sdY6a1Z35oK2tTLdsTepYiL8sSpTzscdPMzoEvzv+Zt8h+ig6RBmu/gJxfCMU+mWSz8aDtAKJzWvupWMu0x+7mLAdCKEOz2VpCLnYZlTKKTLCagAVG2IEF2KOGmfA==
-----END PRIVATE KEY-----`
	publicKeyPEM = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAjRj2X7jBOYLnYD2d/9CRpvjME9IKfJuP7g2jVL3MnIl7BW6Jq9xG1lQqJeaM0rR2NAcIPIW+ygOc4FhCHl6DJgn1xi+4S5Yc0aw9pbLkOF6BCvMQHlJ+w+iZUNmtTFuXNZR2xrwwx52UwgUdpjVO29TB/kq5bW4EDw1TR5mrXzr0Kx8Pzgn6DbBme3HLlhMVpMo58RQToDrCWi4ANahixxsp5eVSA9YlgSozSg38nI2/vzGZkXkP1tzTVIoaquD/ktrvzs+vIAIzzWBxQmvueOSAwAt+3aB/1wvfU6wjawr3V05pz7kH3eDCcWdEozOMBRgTe7j7hh1EZQy+F5n/cQIDAQAB
-----END PUBLIC KEY-----`
)

func GetCampus(c *gin.Context) {
	// 准备请求数据
	requestData := information_dto.RequestData{
		ID:        appId,
		Key:       "5279B8A31A5E9D1114A7442621FA3599",
		Type:      "campus",
		Timestamp: time.Now().Unix(),
		Page:      0,
	}

	// 生成签名
	signature, err := generateSignature(requestData)
	if err != nil {
		libx.Err(c, 500, "生成签名失败", err)
		return
	}

	// 构建请求
	request := information_dto.Request{
		Data: requestData,
		Sign: signature,
		// AppID: appId,
	}

	// 发送请求
	response, err := sendRequest(request)
	if err != nil {
		libx.Err(c, 500, "发送请求失败", err)
		return
	}

	// 处理响应

	if response.Code != 200 {
		libx.Err(c, 500, "请求失败", err)
		return
	}

	// 验证签名
	if err := verifySignature(response.Sign, response.SignArr); err != nil {
		libx.Err(c, 500, "验证签名失败", err)
		return
	}

	// 解密key
	decryptedKey, err := decryptKey(response.Key)
	if err != nil {
		libx.Err(c, 500, "解密key失败", err)
		return
	}

	// 解密result
	decryptedResult, err := decryptResult(string(response.Result), string(decryptedKey), strings.Repeat("\x00", aes.BlockSize))
	if err != nil {
		libx.Err(c, 500, "解密result失败", err)
		return
	}

	var campusInfos []information_entity.CampusInfo
	err = json.Unmarshal([]byte(decryptedResult), &campusInfos)
	if err != nil {
		libx.Err(c, 500, "解析campusInfos失败", err)
		return
	}

	libx.Ok(c, "success", gin.H{
		"campusInfos": campusInfos,
	})

}

func GetCompany(c *gin.Context) {
	// 准备请求数据
	requestData := information_dto.RequestData{
		ID:        appId,
		Key:       "5279B8A31A5E9D1114A7442621FA3599",
		Type:      "company",
		Timestamp: time.Now().Unix(),
		Page:      0,
	}

	// 生成签名
	signature, err := generateSignature(requestData)
	if err != nil {
		libx.Err(c, 500, "生成签名失败", err)
		return
	}

	// 构建请求
	request := information_dto.Request{
		Data: requestData,
		Sign: signature,
		// AppID: appId,
	}

	// 发送请求
	response, err := sendRequest(request)
	if err != nil {
		libx.Err(c, 500, "发送请求失败", err)
		return
	}

	// 处理响应

	if response.Code != 200 {
		libx.Err(c, 500, "请求失败", err)
		return
	}

	// 验证签名
	if err := verifySignature(response.Sign, response.SignArr); err != nil {
		libx.Err(c, 500, "验证签名失败", err)
		return
	}

	// 解密key
	decryptedKey, err := decryptKey(response.Key)
	if err != nil {
		libx.Err(c, 500, "解密key失败", err)
		return
	}

	// 解密result
	decryptedResult, err := decryptResult(string(response.Result), string(decryptedKey), strings.Repeat("\x00", aes.BlockSize))
	if err != nil {
		libx.Err(c, 500, "解密result失败", err)
		return
	}

	var companyInfos []information_entity.CompanyInfo
	err = json.Unmarshal([]byte(decryptedResult), &companyInfos)
	if err != nil {
		libx.Err(c, 500, "解析JSON失败", err)
		return
	}

	libx.Ok(c, "success", gin.H{
		"companyInfos": companyInfos,
	})

}
func GetJinfo(c *gin.Context) {
	// 准备请求数据
	requestData := information_dto.RequestData{
		ID:        appId,
		Key:       "5279B8A31A5E9D1114A7442621FA3599",
		Type:      "jinfo",
		Timestamp: time.Now().Unix(),
		Page:      0,
	}

	// 生成签名
	signature, err := generateSignature(requestData)
	if err != nil {
		libx.Err(c, 500, "生成签名失败", err)
		return
	}

	// 构建请求
	request := information_dto.Request{
		Data: requestData,
		Sign: signature,
		// AppID: appId,
	}

	// 发送请求
	response, err := sendRequest(request)
	if err != nil {
		libx.Err(c, 500, "发送请求失败", err)
		return
	}

	// 处理响应

	if response.Code != 200 {
		libx.Err(c, 500, "请求失败", err)
		return
	}

	// 验证签名
	if err := verifySignature(response.Sign, response.SignArr); err != nil {
		libx.Err(c, 500, "验证签名失败", err)
		return
	}

	// 解密key
	decryptedKey, err := decryptKey(response.Key)
	if err != nil {
		libx.Err(c, 500, "解密key失败", err)
		return
	}

	// 解密result
	decryptedResult, err := decryptResult(string(response.Result), string(decryptedKey), strings.Repeat("\x00", aes.BlockSize))
	if err != nil {
		libx.Err(c, 500, "解密result失败", err)
		return
	}

	var jinfoInfos []information_entity.JinfoInfo
	err = json.Unmarshal([]byte(decryptedResult), &jinfoInfos)
	if err != nil {
		libx.Err(c, 500, "解析JSON失败", err)
		return
	}

	libx.Ok(c, "success", gin.H{
		"jinfoInfos": jinfoInfos,
	})

}

func GetJob(c *gin.Context) {
	// 准备请求数据
	requestData := information_dto.RequestData{
		ID:        appId,
		Key:       "5279B8A31A5E9D1114A7442621FA3599",
		Type:      "job",
		Timestamp: time.Now().Unix(),
		Page:      0,
	}

	// 生成签名
	signature, err := generateSignature(requestData)
	if err != nil {
		libx.Err(c, 500, "生成签名失败", err)
		return
	}

	// 构建请求
	request := information_dto.Request{
		Data: requestData,
		Sign: signature,
		// AppID: appId,
	}

	// 发送请求
	response, err := sendRequest(request)
	if err != nil {
		libx.Err(c, 500, "发送请求失败", err)
		return
	}

	// 处理响应

	if response.Code != 200 {
		libx.Err(c, 500, "请求失败", err)
		return
	}

	// 验证签名
	if err := verifySignature(response.Sign, response.SignArr); err != nil {
		libx.Err(c, 500, "验证签名失败", err)
		return
	}

	// 解密key
	decryptedKey, err := decryptKey(response.Key)
	if err != nil {
		libx.Err(c, 500, "解密key失败", err)
		return
	}

	// 解密result
	decryptedResult, err := decryptResult(string(response.Result), string(decryptedKey), strings.Repeat("\x00", aes.BlockSize))
	if err != nil {
		libx.Err(c, 500, "解密result失败", err)
		return
	}

	// 解析 JSON 数据到 JobInfo 切片
	var jobInfos []information_entity.JobInfo
	err = json.Unmarshal([]byte(decryptedResult), &jobInfos)
	if err != nil {
		libx.Err(c, 500, "解析JSON失败", err)
		return
	}

	libx.Ok(c, "success", gin.H{
		"jobInfos": jobInfos,
	})

}

func GetJobfair(c *gin.Context) {
	// 准备请求数据
	requestData := information_dto.RequestData{
		ID:        appId,
		Key:       "5279B8A31A5E9D1114A7442621FA3599",
		Type:      "jobfair",
		Timestamp: time.Now().Unix(),
		Page:      0,
	}

	// 生成签名
	signature, err := generateSignature(requestData)
	if err != nil {
		libx.Err(c, 500, "生成签名失败", err)
		return
	}

	// 构建请求
	request := information_dto.Request{
		Data: requestData,
		Sign: signature,
		// AppID: appId,
	}

	// 发送请求
	response, err := sendRequest(request)
	if err != nil {
		libx.Err(c, 500, "发送请求失败", err)
		return
	}

	// 处理响应

	if response.Code != 200 {
		libx.Err(c, 500, "请求失败", err)
		return
	}

	// 验证签名
	if err := verifySignature(response.Sign, response.SignArr); err != nil {
		libx.Err(c, 500, "验证签名失败", err)
		return
	}

	// 解密key
	decryptedKey, err := decryptKey(response.Key)
	if err != nil {
		libx.Err(c, 500, "解密key失败", err)
		return
	}

	// 解密result
	decryptedResult, err := decryptResult(string(response.Result), string(decryptedKey), strings.Repeat("\x00", aes.BlockSize))
	if err != nil {
		libx.Err(c, 500, "解密result失败", err)
		return
	}

	var jobfairInfos []information_entity.JobfairInfo
	err = json.Unmarshal([]byte(decryptedResult), &jobfairInfos)
	if err != nil {
		libx.Err(c, 500, "解析JSON失败", err)
		return
	}

	libx.Ok(c, "success", gin.H{
		"jobfairInfos": jobfairInfos,
	})

}

func GetLargefair(c *gin.Context) {
	// 准备请求数据
	requestData := information_dto.RequestData{
		ID:        appId,
		Key:       "5279B8A31A5E9D1114A7442621FA3599",
		Type:      "largefairs",
		Timestamp: time.Now().Unix(),
		Page:      0,
	}

	// 生成签名
	signature, err := generateSignature(requestData)
	if err != nil {
		libx.Err(c, 500, "生成签名失败", err)
		return
	}

	// 构建请求
	request := information_dto.Request{
		Data: requestData,
		Sign: signature,
		// AppID: appId,
	}

	// 发送请求
	response, err := sendRequest(request)
	if err != nil {
		libx.Err(c, 500, "发送请求失败", err)
		return
	}

	// 处理响应

	if response.Code != 200 {
		libx.Err(c, 500, "请求失败", err)
		return
	}

	// 验证签名
	if err := verifySignature(response.Sign, response.SignArr); err != nil {
		libx.Err(c, 500, "验证签名失败", err)
		return
	}

	// 解密key
	decryptedKey, err := decryptKey(response.Key)
	if err != nil {
		libx.Err(c, 500, "解密key失败", err)
		return
	}

	// 解密result
	decryptedResult, err := decryptResult(string(response.Result), string(decryptedKey), strings.Repeat("\x00", aes.BlockSize))
	if err != nil {
		libx.Err(c, 500, "解密result失败", err)
		return
	}

	var largefairsInfos []information_entity.LargefairsInfo
	err = json.Unmarshal([]byte(decryptedResult), &largefairsInfos)
	if err != nil {
		libx.Err(c, 500, "解析JSON失败", err)
		return
	}

	libx.Ok(c, "success", gin.H{
		"largefairsInfos": largefairsInfos,
	})

}

func GetLecture(c *gin.Context) {
	// 准备请求数据
	requestData := information_dto.RequestData{
		ID:        appId,
		Key:       "5279B8A31A5E9D1114A7442621FA3599",
		Type:      "lecture",
		Timestamp: time.Now().Unix(),
		Page:      0,
	}

	// 生成签名
	signature, err := generateSignature(requestData)
	if err != nil {
		libx.Err(c, 500, "生成签名失败", err)
		return
	}

	// 构建请求
	request := information_dto.Request{
		Data: requestData,
		Sign: signature,
		// AppID: appId,
	}

	// 发送请求
	response, err := sendRequest(request)
	if err != nil {
		libx.Err(c, 500, "发送请求失败", err)
		return
	}

	// 处理响应

	if response.Code != 200 {
		libx.Err(c, 500, "请求失败", err)
		return
	}

	// 验证签名
	if err := verifySignature(response.Sign, response.SignArr); err != nil {
		libx.Err(c, 500, "验证签名失败", err)
		return
	}

	// 解密key
	decryptedKey, err := decryptKey(response.Key)
	if err != nil {
		libx.Err(c, 500, "解密key失败", err)
		return
	}

	// 解密result
	decryptedResult, err := decryptResult(string(response.Result), string(decryptedKey), strings.Repeat("\x00", aes.BlockSize))
	if err != nil {
		libx.Err(c, 500, "解密result失败", err)
		return
	}

	var lectureInfos []information_entity.LectureInfo
	err = json.Unmarshal([]byte(decryptedResult), &lectureInfos)
	if err != nil {
		libx.Err(c, 500, "解析JSON失败", err)
		return
	}

	libx.Ok(c, "success", gin.H{
		"lectureInfos": lectureInfos,
	})

}

func GetNews(c *gin.Context) {
	// 准备请求数据
	requestData := information_dto.RequestData{
		ID:        appId,
		Key:       "5279B8A31A5E9D1114A7442621FA3599",
		Type:      "news",
		Timestamp: time.Now().Unix(),
		Page:      0,
	}

	// 生成签名
	signature, err := generateSignature(requestData)
	if err != nil {
		libx.Err(c, 500, "生成签名失败", err)
		return
	}

	// 构建请求
	request := information_dto.Request{
		Data: requestData,
		Sign: signature,
		// AppID: appId,
	}

	// 发送请求
	response, err := sendRequest(request)
	if err != nil {
		libx.Err(c, 500, "发送请求失败", err)
		return
	}

	// 处理响应

	if response.Code != 200 {
		libx.Err(c, 500, "请求失败", err)
		return
	}

	// 验证签名
	if err := verifySignature(response.Sign, response.SignArr); err != nil {
		libx.Err(c, 500, "验证签名失败", err)
		return
	}

	// 解密key
	decryptedKey, err := decryptKey(response.Key)
	if err != nil {
		libx.Err(c, 500, "解密key失败", err)
		return
	}

	// 解密result
	decryptedResult, err := decryptResult(string(response.Result), string(decryptedKey), strings.Repeat("\x00", aes.BlockSize))
	if err != nil {
		libx.Err(c, 500, "解密result失败", err)
		return
	}

	var newsInfos []information_entity.NewsInfo
	err = json.Unmarshal([]byte(decryptedResult), &newsInfos)
	if err != nil {
		libx.Err(c, 500, "解析JSON失败", err)
		return
	}

	libx.Ok(c, "success", gin.H{
		"newsInfos": newsInfos,
	})

}

func GetSinfo(c *gin.Context) {
	// 准备请求数据
	requestData := information_dto.RequestData{
		ID:        appId,
		Key:       "5279B8A31A5E9D1114A7442621FA3599",
		Type:      "sinfo",
		Timestamp: time.Now().Unix(),
		Page:      0,
	}

	// 生成签名
	signature, err := generateSignature(requestData)
	if err != nil {
		libx.Err(c, 500, "生成签名失败", err)
		return
	}

	// 构建请求
	request := information_dto.Request{
		Data: requestData,
		Sign: signature,
		// AppID: appId,
	}

	// 发送请求
	response, err := sendRequest(request)
	if err != nil {
		libx.Err(c, 500, "发送请求失败", err)
		return
	}

	// 处理响应

	if response.Code != 200 {
		libx.Err(c, 500, "请求失败", err)
		return
	}

	// 验证签名
	if err := verifySignature(response.Sign, response.SignArr); err != nil {
		libx.Err(c, 500, "验证签名失败", err)
		return
	}

	// 解密key
	decryptedKey, err := decryptKey(response.Key)
	if err != nil {
		libx.Err(c, 500, "解密key失败", err)
		return
	}

	// 解密result
	decryptedResult, err := decryptResult(string(response.Result), string(decryptedKey), strings.Repeat("\x00", aes.BlockSize))
	if err != nil {
		libx.Err(c, 500, "解密result失败", err)
		return
	}

	var sinfoInfos []information_entity.SinfoInfo
	err = json.Unmarshal([]byte(decryptedResult), &sinfoInfos)
	if err != nil {
		libx.Err(c, 500, "解析JSON失败", err)
		return
	}

	libx.Ok(c, "success", gin.H{
		"sinfoInfos": sinfoInfos,
	})

}

func GetStudent(c *gin.Context) {
	// 准备请求数据
	requestData := information_dto.RequestData{
		ID:        appId,
		Key:       "5279B8A31A5E9D1114A7442621FA3599",
		Type:      "student",
		Timestamp: time.Now().Unix(),
		Page:      0,
	}

	// 生成签名
	signature, err := generateSignature(requestData)
	if err != nil {
		libx.Err(c, 500, "生成签名失败", err)
		return
	}

	// 构建请求
	request := information_dto.Request{
		Data: requestData,
		Sign: signature,
		// AppID: appId,
	}

	// 发送请求
	response, err := sendRequest(request)
	if err != nil {
		libx.Err(c, 500, "发送请求失败", err)
		return
	}

	// 处理响应

	if response.Code != 200 {
		libx.Err(c, 500, "请求失败", err)
		return
	}

	// 验证签名
	if err := verifySignature(response.Sign, response.SignArr); err != nil {
		libx.Err(c, 500, "验证签名失败", err)
		return
	}

	// 解密key
	decryptedKey, err := decryptKey(response.Key)
	if err != nil {
		libx.Err(c, 500, "解密key失败", err)
		return
	}

	// 解密result
	decryptedResult, err := decryptResult(string(response.Result), string(decryptedKey), strings.Repeat("\x00", aes.BlockSize))
	if err != nil {
		libx.Err(c, 500, "解密result失败", err)
		return
	}

	var studentInfos []information_entity.StudentInfo
	err = json.Unmarshal([]byte(decryptedResult), &studentInfos)
	if err != nil {
		libx.Err(c, 500, "解析JSON失败", err)
		return
	}

	libx.Ok(c, "success", gin.H{
		"studentInfos": studentInfos,
	})

}

func GetTeachin(c *gin.Context) {
	// 准备请求数据
	requestData := information_dto.RequestData{
		ID:        appId,
		Key:       "5279B8A31A5E9D1114A7442621FA3599",
		Type:      "teachin",
		Timestamp: time.Now().Unix(),
		Page:      0,
	}

	// 生成签名
	signature, err := generateSignature(requestData)
	if err != nil {
		libx.Err(c, 500, "生成签名失败", err)
		return
	}

	// 构建请求
	request := information_dto.Request{
		Data: requestData,
		Sign: signature,
		// AppID: appId,
	}

	// 发送请求
	response, err := sendRequest(request)
	if err != nil {
		libx.Err(c, 500, "发送请求失败", err)
		return
	}

	// 处理响应

	if response.Code != 200 {
		libx.Err(c, 500, "请求失败", err)
		return
	}

	// 验证签名
	if err := verifySignature(response.Sign, response.SignArr); err != nil {
		libx.Err(c, 500, "验证签名失败", err)
		return
	}

	// 解密key
	decryptedKey, err := decryptKey(response.Key)
	if err != nil {
		libx.Err(c, 500, "解密key失败", err)
		return
	}

	// 解密result
	decryptedResult, err := decryptResult(string(response.Result), string(decryptedKey), strings.Repeat("\x00", aes.BlockSize))
	if err != nil {
		libx.Err(c, 500, "解密result失败", err)
		return
	}

	var teachinInfos []information_entity.TeachinInfo
	err = json.Unmarshal([]byte(decryptedResult), &teachinInfos)
	if err != nil {
		libx.Err(c, 500, "解析JSON失败", err)
		return
	}

	libx.Ok(c, "success", gin.H{
		"teachinInfos": teachinInfos,
	})

}

func generateSignature(data information_dto.RequestData) (string, error) {
	// 获取私钥
	privateKey, err := getPrivateKey(privateKeyPEM)
	if err != nil {
		return "", err
	}

	// 将请求数据序列化为JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	// 计算数据的SHA-1哈希
	hashed := sha1.Sum(jsonData)
	// 使用私钥对哈希进行签名
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA1, hashed[:])
	if err != nil {
		return "", err
	}

	// 将签名转换为Base64字符串
	return base64.StdEncoding.EncodeToString(signature), nil
}

// getPrivateKey 解析PKCS#8格式的私钥
func getPrivateKey(pemData string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, errors.New("解析包含密钥的PEM块失败")
	}

	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	rsaKey, ok := privateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("不是一个RSA私钥")
	}

	return rsaKey, nil
}

func sendRequest(request information_dto.Request) (*information_dto.Response, error) {
	url := "https://job.hdu.edu.cn/service/data/request"
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json;charset=UTF-8")
	req.Header.Set("appId", appId)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response information_dto.Response
	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

func verifySignature(signature string, data information_dto.RequestData) error {
	publicKey, err := getPublicKey(publicKeyPEM)
	if err != nil {
		return err
	}

	signBytes, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return err
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	hashed := sha1.Sum(jsonData)
	err = rsa.VerifyPKCS1v15(publicKey, crypto.SHA1, hashed[:], signBytes)
	if err != nil {
		return err
	}

	return nil
}

func getPublicKey(pemData string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemData))
	if block == nil {
		return nil, errors.New("解析包含密钥的PEM块失败")
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	switch pub := pub.(type) {
	case *rsa.PublicKey:
		return pub, nil
	default:
		return nil, errors.New("不是一个RSA公钥")
	}
}

func decryptKey(encryptedKey string) (string, error) {
	privateKey, err := getPrivateKey(privateKeyPEM)
	if err != nil {
		return "", err
	}

	// 解码 Base64
	decodedText, err := base64.StdEncoding.DecodeString(encryptedKey)
	if err != nil {
		return "", fmt.Errorf("解码base64失败: %v", err)
	}

	// 解密数据
	decryptedText, err := rsa.DecryptPKCS1v15(nil, privateKey, decodedText)
	if err != nil {
		return "", fmt.Errorf("解密文本失败: %v", err)
	}
	return (string)(decryptedText), nil
}

func decryptResult(result string, key string, iv string) (string, error) {
	result = strings.ReplaceAll(result, `\/`, `/`)

	trimmedResult := strings.Trim(result, `"`)
	// 解码 Base64 加密的 result 和 key
	decodedResult, err := base64.StdEncoding.DecodeString(trimmedResult)
	if err != nil {
		return "", fmt.Errorf("解码结果失败: %v", err)
	}

	decodedKey, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return "", fmt.Errorf("解码键失败: %v", err)
	}

	// 创建 AES 块
	block, err := aes.NewCipher(decodedKey)
	if err != nil {
		return "", fmt.Errorf("创建加密块失败: %v", err)
	}

	// 检查初始向量长度是否符合 AES 要求
	if len(iv) != aes.BlockSize {
		return "", fmt.Errorf("无效的初始化向量长度：预期为 %d,实际得到 %d", aes.BlockSize, len(iv))
	}

	// 创建 CBC 解密器
	mode := cipher.NewCBCDecrypter(block, []byte(iv))

	// 解密数据
	decrypted := make([]byte, len(decodedResult))
	mode.CryptBlocks(decrypted, ([]byte)(decodedResult))

	// 去除可能的填充
	decrypted = pkcs7Unpadding(decrypted)

	return string(decrypted), nil
}

// 实现 PKCS7 填充的去除
func pkcs7Unpadding(data []byte) []byte {
	length := len(data)
	padding := int(data[length-1])
	return data[:length-padding]
}
