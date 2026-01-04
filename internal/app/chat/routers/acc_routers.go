// Package routers 路由
package routers

import (
	"github.com/yuuki798/TimerMe3/internal/app/chat/ws"
)

// wsInit ws 路由
func WebsocketInit() {
	ws.Register("login", ws.LoginController)
	ws.Register("heartbeat", ws.HeartbeatController)
	ws.Register("ping", ws.PingController)
}
