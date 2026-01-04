package websocket

//const (
//	// Maximum message size allowed from peer.
//	maxMessageSize = 512
//)

//func createId(uid, toUid string) string {
//	return uid + "->" + toUid
//}

//var upGrader = websocket.Upgrader{
//	ReadBufferSize:  1024,
//	WriteBufferSize: 1024,
//	// 跨域
//	CheckOrigin: func(r *http.Request) bool {
//		return true
//	},
//}

//type SocketManager struct {
//	clients    map[string]*socketClient
//	register   chan *socketClient
//	unregister chan *socketClient
//	reply      chan *Broadcast
//	broadcast  chan *Broadcast
//}

//type socketClient struct {
//	conn     *websocket.Conn
//	send     chan []byte
//	Offline  chan []byte
//	IsClosed bool
//	ID       string
//	SendID   string
//	rdb      *redis.Client
//	UID      string
//}

// SendMsg 发送消息的类型
//type SendMsg struct {
//	Type    int    `json:"type"`
//	Content string `json:"content"`
//}

// ReplyMsg 回复的消息
//type ReplyMsg struct {
//	From    string `json:"from"`
//	Content string `json:"content"`
//	Read    bool   `json:"read"`
//}

// Broadcast 广播类，包括广播内容和源用户
//type Broadcast struct {
//	Client  *socketClient
//	Message []byte
//	Type    int
//}

/**
 * @description: 创建Socket管理器
 */
//func newManager() *SocketManager {
//	return &SocketManager{
//		clients:    make(map[*socketClient]bool),
//		register:   make(chan *socketClient),
//		unregister: make(chan *socketClient),
//		receive:    make(chan map[*socketClient][]byte),
//		broadcast:  make(chan []byte), // 广播
//	}
//}

//var Manager = SocketManager{
//	clients:    make(map[string]*socketClient),
//	register:   make(chan *socketClient),
//	unregister: make(chan *socketClient),
//	reply:      make(chan *Broadcast),
//	broadcast:  make(chan *Broadcast),
//}

/**
 * @description: 接收Socket连接
 */

//func (m *SocketManager) Run() {
//	for {
//		select {
//		// 处理新客户端注册
//		case client := <-m.register:
//
//			m.clients[client.ID] = client
//
//			recipient, recipientOnline := m.clients[client.SendID]
//			if recipientOnline {
//				replyMsg := &ReplyMsg{
//					Content: "对方已经上线,更新已读状态",
//					Read:    true,
//				}
//				err := MarshalAndWrite(replyMsg, recipient)
//				if err != nil {
//					log.Println("消息发送失败:", err)
//				}
//			} else {
//				replyMsg := &ReplyMsg{
//					Content: "对方不在线",
//				}
//				err := MarshalAndWrite(replyMsg, client)
//				if err != nil {
//					log.Println("消息发送失败:", err)
//				}
//			}
//		// 处理客户端注销
//		case client := <-m.unregister:
//			if _, ok := m.clients[client.ID]; ok {
//				replyMsg := &ReplyMsg{
//					Content: "已断开与服务器的连接",
//				}
//				err := MarshalAndWrite(replyMsg, client)
//				if err != nil {
//					log.Println("消息发送失败:", err)
//				}
//				delete(m.clients, client.ID)
//				close(client.send)
//				close(client.Offline)
//				err = client.conn.Close()
//				if err != nil {
//					log.Println("关闭连接失败:", err)
//				}
//				log.Println("客户端断开连接:", client.ID)
//			}
//
//		// 处理消息
//		case reply := <-m.reply:
//			message := reply.Message
//			sendID := reply.Client.SendID
//			recipient, recipientOnline := m.clients[sendID]
//
//			if recipientOnline {
//				replyMsg := &ReplyMsg{
//					From:    reply.Client.ID,
//					Content: string(message),
//					Read:    true,
//				}
//				if err := MarshalAndWrite(replyMsg, recipient); err != nil {
//					log.Println("消息发送失败:", err)
//					close(recipient.send)
//					delete(m.clients, recipient.ID)
//					err = recipient.conn.Close()
//					if err != nil {
//						log.Println("关闭连接失败:", err)
//					}
//				} else {
//					reply.Client.send <- message
//					err = driver.InsertMessage(rdsx.Cache.GetRedis(), sendID, string(message), true, reply.Client.ID)
//					if err != nil {
//						log.Println("消息存储失败:", err)
//					}
//				}
//			} else {
//				reply.Client.Offline <- message
//				err := driver.InsertMessage(rdsx.Cache.GetRedis(), sendID, string(message), false, reply.Client.ID)
//				if err != nil {
//					log.Println("消息存储失败:", err)
//				}
//			}
//
//		// 处理广播(reserved)
//		case broadcast := <-m.broadcast:
//			message := broadcast.Message
//			for _, client := range m.clients {
//				replyMsg := &ReplyMsg{
//					From:    broadcast.Client.SendID,
//					Content: string(message),
//					Read:    true,
//				}
//				if err := MarshalAndWrite(replyMsg, broadcast.Client); err != nil {
//					log.Println("广播消息发送失败:", err)
//					close(client.send)
//					delete(m.clients, client.ID)
//				} else {
//					err = driver.InsertMessage(rdsx.Cache.GetRedis(), client.ID, string(message), true, client.SendID)
//					if err != nil {
//						log.Println("消息存储失败:", err)
//					}
//				}
//			}
//		}
//	}
//}
