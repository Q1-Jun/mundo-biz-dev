package websocket

//func (c *socketClient) Close() {
//	c.IsClosed = true
//	Manager.unregister <- c
//}
//
//func MarshalAndWrite(reply *ReplyMsg, client *socketClient) error {
//	if client.IsClosed {
//		return fmt.Errorf("客户端已经关闭")
//	}
//	msg, err := json.Marshal(reply)
//	if err != nil {
//		return fmt.Errorf("json格式化失败:%v", err)
//	}
//	err = client.conn.WriteMessage(websocket.TextMessage, msg)
//	if err != nil {
//		return fmt.Errorf("发送消息失败:%v", err)
//	}
//	return nil
//}
