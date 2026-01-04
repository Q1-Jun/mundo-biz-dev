package ws

import (
	"fmt"
	"sync"
)

const (
	// 用户连接超时时间
	heartbeatExpirationTime = 6 * 60
	maxClients              = 10000 // 最大连接数
)

// GetUserKey 获取用户key
func GetUserKey(appID uint32, userID string) (key string) {
	key = fmt.Sprintf("%d_%s", appID, userID)
	return
}

// DisposeFunc 处理函数
type DisposeFunc func(client *Client, seq string, message []byte) (code uint32, msg string, data interface{})

var (
	handlers        = make(map[string]DisposeFunc)
	handlersRWMutex sync.RWMutex
)

const (
	defaultAppID = 101 // 默认平台ID(web)
	mobileAppID  = 102
)

var (
	clientManager = NewClientManager()                  // 管理者
	appIDs        = []uint32{defaultAppID, mobileAppID} // 全部的平台
	serverIp      string
	serverPort    string
)
