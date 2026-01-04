package ws

import (
	"fmt"
	"github.com/yuuki798/TimerMe3/internal/app/chat/cache"
	"github.com/yuuki798/TimerMe3/internal/app/chat/helper"
	"github.com/yuuki798/TimerMe3/internal/app/chat/models"
	"sync"
	"time"
)

// ClientManager 连接管理，一个manager可以代表1个群聊
type ClientManager struct {
	Clients         map[*Client]bool   // 全部的连接
	ClientsLock     sync.RWMutex       // 读写锁
	User2Client     map[string]*Client // 登录的用户 // appID+uuid
	User2ClientLock sync.RWMutex       // 读写锁
	Register        chan *Client       // 连接连接处理
	Login           chan *loginEvent   // 用户登录处理
	Unregister      chan *Client       // 断开连接处理程序
	Broadcast       chan []byte        // 广播 向全部成员发送数据
}

// NewClientManager 创建连接管理
func NewClientManager() *ClientManager {
	return &ClientManager{
		Clients:     make(map[*Client]bool),
		User2Client: make(map[string]*Client),
		Register:    make(chan *Client, 1000),
		Login:       make(chan *loginEvent, 1000),
		Unregister:  make(chan *Client, 1000),
		Broadcast:   make(chan []byte, 1000),
	}
}

func (this *ClientManager) ClientExist(client *Client) bool {
	this.ClientsLock.RLock()
	defer this.ClientsLock.RUnlock()

	_, ok := this.Clients[client]
	return ok
}

func (this *ClientManager) GetAllClients() map[*Client]bool {
	this.ClientsLock.RLock()
	defer this.ClientsLock.RUnlock()
	// 浅拷贝，因为深拷贝线程不安全。
	clients := make(map[*Client]bool, len(this.Clients))
	for key, value := range this.Clients {
		clients[key] = value
	}
	return clients
}

// ClientsRange 遍历
// Deprecated: 这玩意有点花哨，用不到他的bool返回值，毕竟有锁了。 todo
func (this *ClientManager) ClientsRange(f func(client *Client, value bool) (result bool)) {
	this.ClientsLock.RLock()
	defer this.ClientsLock.RUnlock()
	for key, value := range this.Clients {
		result := f(key, value)
		if result == false {
			return
		}
	}
	return
}

// Deprecated: 获取长度锁住整个client，不划算，所以使用原子缓存长度。注意维持数据 todo
func (this *ClientManager) GetClientsLen() int {
	this.ClientsLock.RLock()
	defer this.ClientsLock.RUnlock()
	// 关键：这里的defer会在值计算完之后，return之前执行。
	return len(this.Clients)
}

// AddClient 添加客户端
func (this *ClientManager) AddClient(client *Client) {
	this.ClientsLock.Lock()
	defer this.ClientsLock.Unlock()
	this.Clients[client] = true
}

// DelClients 删除客户端
func (this *ClientManager) DelClients(client *Client) {
	this.ClientsLock.Lock()
	defer this.ClientsLock.Unlock()
	if _, ok := this.Clients[client]; ok {
		delete(this.Clients, client)
	}
}

// GetUserClient 获取用户的连接
func (this *ClientManager) GetUserClient(appID uint32, userID string) *Client {
	this.User2ClientLock.RLock()
	defer this.User2ClientLock.RUnlock()
	userKey := GetUserKey(appID, userID)
	if value, ok := this.User2Client[userKey]; ok {
		return value
	}
	return nil
}

// Deprecated: 获取长度锁住整个，不划算，所以使用原子缓存长度。注意维持数据 todo
func (this *ClientManager) GetUser2ClientLen() (userLen int) {
	this.User2ClientLock.RLock()
	defer this.User2ClientLock.RUnlock()
	return len(this.User2Client)
}

// AddUsers 添加用户
func (this *ClientManager) AddUsers(key string, client *Client) {
	this.User2ClientLock.Lock()
	defer this.User2ClientLock.Unlock()
	this.User2Client[key] = client
}

func (this *ClientManager) DelUser2Client(client *Client) bool {
	this.User2ClientLock.Lock()
	defer this.User2ClientLock.Unlock()
	key := GetUserKey(client.AppID, client.UserID)
	if _, ok := this.User2Client[key]; ok {
		delete(this.User2Client, key)
		return true
	}
	return false
}

// GetUserKeys 获取用户的key
func (this *ClientManager) GetUserKeys() []string {
	this.User2ClientLock.RLock()
	defer this.User2ClientLock.RUnlock()
	userKeys := make([]string, 0, len(this.User2Client))
	for key := range this.User2Client {
		userKeys = append(userKeys, key)
	}
	return userKeys
}

func (this *ClientManager) GetUserList(appID uint32) (userList []string) {
	userList = make([]string, 0)
	this.User2ClientLock.RLock()
	defer this.User2ClientLock.RUnlock()
	for _, v := range this.User2Client {
		if v.AppID == appID {
			userList = append(userList, v.UserID)
		}
	}
	fmt.Println("GetUserList len:", len(this.User2Client))
	return
}

// GetAllUserClients 获取用户的key
func (this *ClientManager) GetAllUserClients() (clients []*Client) {
	clients = make([]*Client, 0)
	this.User2ClientLock.RLock()
	defer this.User2ClientLock.RUnlock()
	for _, v := range this.User2Client {
		clients = append(clients, v)
	}
	return
}

// sendAll 向全部成员(除了自己)发送数据
func (this *ClientManager) sendAll(message []byte, ignoreClient *Client) {
	// 这里client的引用是一个副本，就算在manager被删了，引用没消失，就不会被回收，也就是说这次发送完才会被回收
	clients := this.GetAllUserClients()
	for _, conn := range clients {
		if conn != ignoreClient {
			conn.SendMsg(message)
		}
	}
}

// sendAppIDAll 向全部成员(除了自己)发送数据
func (this *ClientManager) sendAppIDAll(message []byte, appID uint32, ignoreClient *Client) {
	clients := this.GetAllUserClients()
	for _, conn := range clients {
		if conn != ignoreClient && conn.AppID == appID {
			conn.SendMsg(message)
		}
	}
}

// EventRegister 用户建立连接事件
func (this *ClientManager) EventRegister(client *Client) {
	this.AddClient(client)
	fmt.Println("EventRegister 用户建立连接", client.Addr)
	//client.Send <- []byte("连接成功")
}

func (this *ClientManager) EventLogin(loginEvent *loginEvent) {
	client := loginEvent.Client
	if this.ClientExist(client) {
		userKey := loginEvent.GetKey()
		this.AddUsers(userKey, loginEvent.Client)
	} else {
		fmt.Println("EventLogin 用户登录失败，连接不存在", client.Addr, loginEvent.AppID, loginEvent.UserID)
		return
	}
	fmt.Println("EventLogin 用户登录", client.Addr, loginEvent.AppID, loginEvent.UserID)
	msgID := helper.GetMsgIDTime()
	_, _ = SendUserMessageAll(loginEvent.AppID, loginEvent.UserID, msgID, models.MessageCmdEnter, "哈喽~")
}

// EventUnregister 用户断开连接
func (this *ClientManager) EventUnregister(client *Client) {
	this.DelClients(client)

	// 删除用户连接
	deleteResult := this.DelUser2Client(client)
	if deleteResult == false {
		// 不是当前连接的客户端
		return
	}

	// 清除redis登录数据
	userOnline, err := cache.GetUserOnlineInfo(client.GetUserKey())
	if err == nil {
		userOnline.LogOut()
		_ = cache.SetUserOnlineInfo(client.GetUserKey(), userOnline)
	}

	// 关闭 chan
	fmt.Println("EventUnregister 用户断开连接", client.Addr, client.AppID, client.UserID)
	if client.UserID != "" {
		msgId := helper.GetMsgIDTime()
		_, _ = SendUserMessageAll(client.AppID, client.UserID, msgId, models.MessageCmdExit, "用户已经离开~")
	}
}

// 管道处理程序
func (this *ClientManager) start() {
	for {
		select {
		case conn := <-this.Register:
			// 建立连接事件
			this.EventRegister(conn)
		case l := <-this.Login:
			// 用户登录
			this.EventLogin(l)
		case conn := <-this.Unregister:
			// 断开连接事件
			this.EventUnregister(conn)
		case message := <-this.Broadcast:
			// 广播事件
			clients := this.GetAllClients()
			for conn := range clients {
				select {
				// 值传递
				case conn.Send <- message:
				default:
					close(conn.Send)
				}
			}
		}
	}
}

// Deprecated: 没被调用，不知道干嘛
func GetManagerInfo(isDebug string) (managerInfo map[string]interface{}) {
	managerInfo = make(map[string]interface{})
	managerInfo["clientsLen"] = clientManager.GetClientsLen()        // 客户端连接数
	managerInfo["usersLen"] = clientManager.GetUser2ClientLen()      // 登录用户数
	managerInfo["chanRegisterLen"] = len(clientManager.Register)     // 未处理连接事件数
	managerInfo["chanLoginLen"] = len(clientManager.Login)           // 未处理登录事件数
	managerInfo["chanUnregisterLen"] = len(clientManager.Unregister) // 未处理退出登录事件数
	managerInfo["chanBroadcastLen"] = len(clientManager.Broadcast)   // 未处理广播事件数
	if isDebug == "true" {
		addrList := make([]string, 0)
		clientManager.ClientsRange(func(client *Client, value bool) (result bool) {
			addrList = append(addrList, client.Addr)
			return true
		})
		users := clientManager.GetUserKeys()
		managerInfo["clients"] = addrList // 客户端列表
		managerInfo["users"] = users      // 登录用户列表
	}
	return
}

// GetUserClient 获取用户所在的连接
func GetUserClient(appID uint32, userID string) (client *Client) {
	client = clientManager.GetUserClient(appID, userID)
	return
}

// ClearTimeoutConnections 定时清理超时连接
func ClearTimeoutConnections() {
	currentTime := uint64(time.Now().Unix())
	clients := clientManager.GetAllClients()
	for client := range clients {
		if client.IsHeartbeatTimeout(currentTime) {
			fmt.Println("心跳时间超时 关闭连接", client.Addr, client.UserID, client.LoginTime, client.HeartbeatTime)
			_ = client.Socket.Close()
		}
	}
}

// 结构不是很好，但够用目前
func GetUserList(appID uint32) (userList []string) {
	fmt.Println("获取全部用户", appID)
	userList = clientManager.GetUserList(appID)
	return
}

// AllSendMessages 全员广播
func AllSendMessages(appID uint32, userID string, data string) {
	fmt.Println("全员广播", appID, userID, data)
	ignoreClient := clientManager.GetUserClient(appID, userID)
	clientManager.sendAppIDAll([]byte(data), appID, ignoreClient)
}
