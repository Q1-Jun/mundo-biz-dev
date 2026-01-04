package websocket

//func (c *socketClient) readPump(ctx context.Context, wg *sync.WaitGroup) {
//	defer wg.Done()
//	defer c.Close()
//	c.conn.SetReadLimit(maxMessageSize)
//	messages, _ := driver.FirstGetMany(c.rdb, c.ID)
//	for _, message := range messages {
//		replyMsg := &ReplyMsg{
//			From:    message.From,
//			Content: message.Content,
//			Read:    message.Read,
//		}
//		err := MarshalAndWrite(replyMsg, c)
//		if err != nil {
//			log.Println("发送消息失败", err)
//		}
//	}
//	for {
//		select {
//		case <-ctx.Done():
//			return
//		default:
//			c.conn.PongHandler()
//			sendMsg := new(SendMsg)
//			if err := c.conn.ReadJSON(sendMsg); err != nil {
//				log.Println("数据格式不正确", err)
//				return
//			}
//			if sendMsg.Type == 1 {
//				Manager.reply <- &Broadcast{
//					Client:  c,
//					Message: []byte(sendMsg.Content),
//					Type:    sendMsg.Type,
//				}
//			}
//		}
//	}
//}
//
//func (c *socketClient) writePump(ctx context.Context, wg *sync.WaitGroup) {
//	defer wg.Done()
//	defer c.Close()
//	for {
//		select {
//		case <-ctx.Done():
//			return
//		case message, ok := <-c.send:
//			if !ok {
//				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
//				return
//			}
//			err := driver.InsertMessage(c.rdb, c.ID, string(message), true, c.ID)
//			if err != nil {
//				log.Println("消息存储失败", err)
//				replyMsg := &ReplyMsg{
//					Content: "消息存储失败",
//				}
//				err = MarshalAndWrite(replyMsg, c)
//				if err != nil {
//					log.Println("发送消息失败", err)
//				}
//				return
//			}
//			log.Println(c.ID, "接受消息:", string(message))
//			replyMsg := &ReplyMsg{
//				From:    c.ID,
//				Content: fmt.Sprintf("%s", string(message)),
//				Read:    true,
//			}
//			err = MarshalAndWrite(replyMsg, c)
//			if err != nil {
//				log.Println("发送消息失败", err)
//			}
//		case message, ok := <-c.Offline:
//			if !ok {
//				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
//				return
//			}
//			err := driver.InsertMessage(c.rdb, c.ID, string(message), false, c.ID)
//			if err != nil {
//				log.Println("消息存储失败", err)
//				replyMsg := &ReplyMsg{
//					Content: "消息存储失败",
//				}
//				err = MarshalAndWrite(replyMsg, c)
//				if err != nil {
//					log.Println("发送消息失败", err)
//				}
//				return
//			}
//			log.Println(c.ID, "接受消息:", string(message))
//			replyMsg := &ReplyMsg{
//				From:    c.ID,
//				Content: fmt.Sprintf("%s", string(message)),
//				Read:    false,
//			}
//			err = MarshalAndWrite(replyMsg, c)
//			if err != nil {
//				log.Println("发送消息失败", err)
//			}
//		}
//	}
//}
//
//func WsHandler(c *gin.Context) {
//	uid := strconv.Itoa(int(libx.Uid(c)))
//	//uid := c.Query("uid")
//	toUid := c.Query("toUid")
//	conn, err := upGrader.Upgrade(c.Writer, c.Request, nil)
//	if err != nil {
//		http.NotFound(c.Writer, c.Request)
//		log.Println(err)
//		return
//	}
//	client := &socketClient{
//		ID:       createId(uid, toUid),
//		SendID:   createId(toUid, uid),
//		conn:     conn,
//		send:     make(chan []byte, 1024),
//		rdb:      rdsx.Cache.GetRedis(),
//		UID:      uid,
//		Offline:  make(chan []byte, 1024),
//		IsClosed: false,
//	}
//	Manager.register <- client
//
//	var wg sync.WaitGroup
//	ctx, cancel := context.WithCancel(context.Background())
//	wg.Add(2)
//	go client.writePump(ctx, &wg)
//	go client.readPump(ctx, &wg)
//
//	go func() {
//		wg.Wait()
//		cancel()
//	}()
//}
//
//func MessageDelete(c *gin.Context) {
//	uid := strconv.Itoa(int(libx.Uid(c)))
//	//uid := c.Query("uid")
//	toUid := c.Query("toUid")
//	ID := createId(uid, toUid)
//	err := driver.DeleteMessages(rdsx.Cache.GetRedis(), ID)
//	if err != nil {
//		libx.Err(c, http.StatusInternalServerError, "删除失败", err)
//	}
//	libx.Ok(c, "删除成功")
//}
//
//// BroadcastMessage (reserved)
//func BroadcastMessage(c *gin.Context) {
//	uid := strconv.Itoa(int(libx.Uid(c)))
//
//	//uid := c.Query("uid")
//	client := &socketClient{
//		UID:  uid,
//		send: make(chan []byte, 1024),
//		rdb:  rdsx.Cache.GetRedis(),
//	}
//	sendMsg := new(SendMsg)
//	if err := c.BindJSON(&sendMsg); err != nil {
//		log.Println("数据格式不正确", err)
//		return
//	}
//	if sendMsg.Type == 1 {
//		Manager.reply <- &Broadcast{
//			Client:  client,
//			Message: []byte(sendMsg.Content),
//			Type:    sendMsg.Type,
//		}
//	}
//}
// hello
