package wsutil

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// WebSocket 工具类
type WebSocketManager struct {
	upgrader       websocket.Upgrader
	clients        map[string]*websocket.Conn            // 客户端连接池
	clientsMutex   sync.RWMutex                          // 客户端连接池锁
	messageHandler func(clientID string, message []byte) // 消息处理器
}

// 配置选项
type Config struct {
	ReadBufferSize  int
	WriteBufferSize int
	CheckOrigin     func(r *http.Request) bool
}

// 默认配置
var defaultConfig = Config{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // 默认允许所有跨域请求
	},
}

// 新建 WebSocket 管理器
func NewWebSocketManager(config ...Config) *WebSocketManager {
	cfg := defaultConfig
	if len(config) > 0 {
		cfg = config[0]
	}

	return &WebSocketManager{
		upgrader: websocket.Upgrader{
			ReadBufferSize:  cfg.ReadBufferSize,
			WriteBufferSize: cfg.WriteBufferSize,
			CheckOrigin:     cfg.CheckOrigin,
		},
		clients:      make(map[string]*websocket.Conn),
		clientsMutex: sync.RWMutex{},
	}
}

// 设置消息处理器
func (m *WebSocketManager) SetMessageHandler(handler func(clientID string, message []byte)) {
	m.messageHandler = handler
}

// 升级为 WebSocket 连接
func (m *WebSocketManager) Upgrade(w http.ResponseWriter, r *http.Request, clientID string) error {
	conn, err := m.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return err
	}

	// 添加客户端到连接池
	m.addClient(clientID, conn)

	// 设置关闭连接时的处理
	conn.SetCloseHandler(func(code int, text string) error {
		m.removeClient(clientID)
		return nil
	})

	// 启动读取消息的 goroutine
	go m.readMessages(clientID, conn)

	return nil
}

// 读取客户端消息
func (m *WebSocketManager) readMessages(clientID string, conn *websocket.Conn) {
	defer func() {
		conn.Close()
		m.removeClient(clientID)
	}()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Client %s disconnected unexpectedly: %v", clientID, err)
			}
			break
		}

		// 如果有消息处理器，则调用
		if m.messageHandler != nil {
			m.messageHandler(clientID, message)
		}
	}
}

// 发送消息到指定客户端
func (m *WebSocketManager) SendToClient(clientID string, message interface{}) error {
	m.clientsMutex.RLock()
	conn, ok := m.clients[clientID]
	m.clientsMutex.RUnlock()

	if !ok {
		return errors.New("client not found")
	}

	msgBytes, err := json.Marshal(message)
	if err != nil {
		return err
	}

	return conn.WriteMessage(websocket.TextMessage, msgBytes)
}

// 广播消息给所有客户端
func (m *WebSocketManager) Broadcast(message interface{}) error {
	msgBytes, err := json.Marshal(message)
	if err != nil {
		return err
	}

	m.clientsMutex.RLock()
	defer m.clientsMutex.RUnlock()

	for clientID, conn := range m.clients {
		if err := conn.WriteMessage(websocket.TextMessage, msgBytes); err != nil {
			log.Printf("Failed to send message to client %s: %v", clientID, err)
			// 可以选择在这里移除失败的客户端
		}
	}

	return nil
}

// 获取所有客户端ID
func (m *WebSocketManager) GetClientIDs() []string {
	m.clientsMutex.RLock()
	defer m.clientsMutex.RUnlock()

	ids := make([]string, 0, len(m.clients))
	for id := range m.clients {
		ids = append(ids, id)
	}

	return ids
}

// 获取客户端数量
func (m *WebSocketManager) GetClientCount() int {
	m.clientsMutex.RLock()
	defer m.clientsMutex.RUnlock()

	return len(m.clients)
}

// 添加客户端到连接池
func (m *WebSocketManager) addClient(clientID string, conn *websocket.Conn) {
	m.clientsMutex.Lock()
	defer m.clientsMutex.Unlock()

	m.clients[clientID] = conn
	log.Printf("Client %s connected", clientID)
}

// 从连接池移除客户端
func (m *WebSocketManager) removeClient(clientID string) {
	m.clientsMutex.Lock()
	defer m.clientsMutex.Unlock()

	if _, ok := m.clients[clientID]; ok {
		delete(m.clients, clientID)
		log.Printf("Client %s disconnected", clientID)
	}
}
