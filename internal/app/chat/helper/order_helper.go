// Package helper 帮助函数
package helper

import "github.com/google/uuid"

func GetMsgIDTime() string {
	myuuid, _ := uuid.NewV7()
	return myuuid.String()
}
