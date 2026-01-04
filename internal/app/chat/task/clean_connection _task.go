// Package task 定时任务
package task

import (
	"fmt"
	"github.com/yuuki798/TimerMe3/internal/app/chat/ws"
	"runtime/debug"
	"time"
)

// Init 初始化
func Init() {
	Timer(3*time.Second, 30*time.Second, cleanConnection, "", nil, nil)

}

// cleanConnection 清理超时连接
func cleanConnection(param interface{}) (result bool) {
	result = true
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("ClearTimeoutConnections stop", r, string(debug.Stack()))
		}
	}()
	fmt.Println("定时任务，清理超时连接", param)
	ws.ClearTimeoutConnections()
	return
}
