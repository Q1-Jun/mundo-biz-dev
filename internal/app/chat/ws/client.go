package ws

import (
	"fmt"
	"github.com/gorilla/websocket"
	"runtime/debug"
)

// Client 用户连接
type Client struct {
	Addr          string          // 客户端地址
	Socket        *websocket.Conn // 用户连接
	Send          chan []byte     // 待发送的数据
	AppID         uint32          // 登录的平台ID app/web/ios
	UserID        string          // 用户ID，用户登录以后才有
	FirstTime     uint64          // 首次连接事件
	HeartbeatTime uint64          // 用户上次心跳时间
	LoginTime     uint64          // 登录时间 登录以后才有
}

// NewClient 初始化
func NewClient(addr string, socket *websocket.Conn, firstTime uint64) *Client {
	return &Client{
		Addr:          addr,
		Socket:        socket,
		Send:          make(chan []byte, 100),
		FirstTime:     firstTime,
		HeartbeatTime: firstTime,
	}
}

func (this *Client) GetUserKey() (key string) {
	key = GetUserKey(this.AppID, this.UserID)
	return
}

// 读取客户端数据
func (this *Client) read() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("write stop", string(debug.Stack()), r)
		}
	}()
	defer func() {
		fmt.Println("读取客户端数据 关闭send", this)
		close(this.Send)
	}()
	for {
		_, message, err := this.Socket.ReadMessage()
		if err != nil {
			fmt.Println("读取客户端数据 错误", this.Addr, err)
			return
		}

		// 处理程序
		fmt.Println("读取客户端数据 处理:", string(message))
		ProcessData(this, message)
	}
}

// 向客户端写数据
func (this *Client) write() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("write stop", string(debug.Stack()), r)
		}
	}()
	defer func() {
		clientManager.Unregister <- this
		_ = this.Socket.Close()
		fmt.Println("Client发送数据 defer", this)
	}()
	for {
		select {
		case message, ok := <-this.Send:
			if !ok {
				// 发送数据错误 关闭连接
				fmt.Println("Client发送数据 关闭连接", this.Addr, "ok", ok)
				return
			}
			_ = this.Socket.WriteMessage(websocket.TextMessage, message)
		}
	}
}

// SendMsg 发送数据
func (this *Client) SendMsg(msg []byte) {
	if this == nil {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("SendMsg stop:", r, string(debug.Stack()))
		}
	}()
	this.Send <- msg
}

// Login 用户登录
func (this *Client) Login(appID uint32, userID string, loginTime uint64) {
	this.AppID = appID
	this.UserID = userID
	this.LoginTime = loginTime
	// 登录成功=心跳一次
	this.Heartbeat(loginTime)
}

// Heartbeat 用户心跳
func (this *Client) Heartbeat(currentTime uint64) {
	this.HeartbeatTime = currentTime
	return
}

// IsHeartbeatTimeout 心跳超时
func (this *Client) IsHeartbeatTimeout(currentTime uint64) bool {
	return this.HeartbeatTime+heartbeatExpirationTime <= currentTime
}

// IsLogin 是否登录了
func (this *Client) IsLogin() bool {
	return this.UserID != ""
}
