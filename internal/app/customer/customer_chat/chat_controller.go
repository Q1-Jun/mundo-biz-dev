package customer_chat

//
//import (
//	"encoding/json"
//	"github.com/gin-gonic/gin"
//	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
//	"github.com/yuuki798/TimerMe3/core/ginx/rdsx"
//	"github.com/yuuki798/TimerMe3/internal/app/friend_group/group/group_entity"
//	"github.com/yuuki798/TimerMe3/internal/app/user/user_entity"
//	"github.com/yuuki798/TimerMe3/internal/util"
//	"log"
//	"net/http"
//	"strconv"
//	"time"
//)
//
//type SendMessageReq struct {
//	Content string `json:"content"`
//	GroupId uint   `json:"group_id"` // 前台不传，后台传
//}
//
//const (
//	CustomerServiceGroupNamePrefix = "个人客服群组:"
//	OfficialOwnerId                = 23 // 官方客服群组的群主
//)
//
//func SendMessage(c *gin.Context) {
//	var req SendMessageReq
//	c.ShouldBindJSON(&req)
//	if req.Content == "" {
//		util.ClientError(c, util.QueryParamError, "用户内容不能为空")
//		return
//	}
//	uid := util.Uid(c)
//	var group group_entity.Group
//	if req.GroupId == 0 {
//		tx := dbx.DB.Model(&group_entity.Group{}).Where("is_customer_service = ? and name=?", true, CustomerServiceGroupNamePrefix+strconv.Itoa(int(uid))).
//			FirstOrCreate(&group, group_entity.Group{
//				OwnerID:           OfficialOwnerId,
//				Name:              CustomerServiceGroupNamePrefix + strconv.Itoa(int(util.Uid(c))),
//				IsCustomerService: true,
//				Announcement:      "你好👋，欢迎来到个人客服群组，请在这里提出你的问题，我们会尽快回复你。",
//				CustomerId:        util.Uid(c),
//			})
//		if tx.Error != nil {
//			util.ClientError(c, util.ServerError, "创建客服群组失败"+tx.Error.Error())
//			return
//		}
//		// 刚创建，初始化成员
//		if group.CreatedAt.After(time.Now().Add(time.Minute * (-1))) {
//			// 添置群成员
//			var groupMemberList []group_entity.GroupMember
//			var adminIds []uint
//			tx = dbx.DB.Model(&user_entity.MundoUser{}).
//				Where("role = ?", "admin").
//				Pluck("id", &adminIds)
//			if tx.Error != nil {
//				util.ServerError(c, util.ServerError, "获取管理员列表失败"+tx.Error.Error())
//				return
//			}
//			for _, adminId := range adminIds {
//				groupMemberList = append(groupMemberList, group_entity.GroupMember{
//					GroupID:  group.ID,
//					UserID:   adminId,
//					Role:     group_entity.AdminRole,
//					JoinedAt: time.Now(),
//				})
//			}
//			groupMemberList = append(groupMemberList, group_entity.GroupMember{
//				GroupID:  group.ID,
//				UserID:   util.Uid(c),
//				Role:     group_entity.MemberRole,
//				JoinedAt: time.Now(),
//			})
//
//			tx = dbx.DB.Model(&group_entity.GroupMember{}).Create(&groupMemberList)
//			if tx.Error != nil {
//				util.ServerError(c, util.ServerError, "添加群成员失败"+tx.Error.Error())
//				return
//			}
//		}
//	} else {
//		if !IsGroupMember(uid, req.GroupId) {
//			util.ClientError(c, util.PermissionDeniedError, "你不是该群组成员，无法发送消息")
//			return
//		}
//		tx := dbx.DB.Model(&group_entity.Group{}).
//			Where("id = ? and is_customer_service = ?", req.GroupId, true).
//			First(&group)
//		if tx.Error != nil {
//			util.ClientError(c, util.PermissionDeniedError, "该群组不存在或不是客服群组")
//			return
//		}
//	}
//	//1.检查该用户是否有客服群组，没有创建 2.向客服群组发送消息，redis publish,存7天。
//	//rdsx.Cache.GetRedis().Publish()
//	publishMessage := &Message{
//		Content:  req.Content,
//		Uid:      uid,
//		Username: util.GetUsername(c),
//	}
//	messageBytes, _ := json.Marshal(publishMessage)
//	// 先发布消息
//	rdsx.Cache.GetRedis().Publish("timerme:customer_service:group:"+strconv.Itoa(int(group.ID)), messageBytes)
//	// 再存到list
//	rdsx.Cache.GetRedis().RPush("timerme:customer_service:history:group:"+strconv.Itoa(int(group.ID)), messageBytes)
//	// 设置过期时间为7天
//	rdsx.Cache.GetRedis().Expire("timerme:customer_service:history:group:"+strconv.Itoa(int(group.ID)), 7*24*time.Hour)
//	util.Ok(c, "消息发送成功", gin.H{
//		"group_id":  group.ID,
//		"content":   req.Content,
//		"uid":       uid,
//		"timestamp": time.Now().Unix(),
//		"message":   "请耐心等待客服回复，我们会尽快处理您的问题。",
//	})
//}
//
//// ===================================================================
//
//type Controller struct {
//	service *Service
//}
//
//func NewController(service *Service) *Controller {
//	return &Controller{
//		service: service,
//	}
//}
//
//type customerWebSocketReq struct {
//	GroupId uint   `form:"group_id"`
//	Type    string `form:"type"` // "front" 或 "back"
//}
//
//func (this *Controller) CustomerWebSocket(c *gin.Context) {
//	uid := util.Uid(c)
//
//	// 解析请求参数
//	var req customerWebSocketReq
//	c.ShouldBindQuery(c)
//	if req.Type == "" {
//		req.Type = "front"
//	}
//	if req.Type == "back" && req.GroupId == 0 {
//		util.ClientError(c, util.QueryParamError, "group_id不能为空")
//		return
//	}
//	// 定位group
//	var group *group_entity.Group
//	var err error
//
//	if req.Type == "front" {
//		// 1. 检查/创建客服群组
//		group, err = this.service.GetOrCreateCustomerServiceGroup(uid)
//		if err != nil {
//			util.ServerError(c, util.DefaultError, "获取或创建客服群组失败: "+err.Error())
//			return
//		}
//	} else {
//		// 那就是后台，需要验证admin身份和群组存在性
//		role := util.GetRole(c)
//		if role != "admin" {
//			util.ClientError(c, util.PermissionDeniedError, "你没有权限访问该后台接口")
//			return
//		}
//		if !IsGroupMember(uid, req.GroupId) {
//			util.ClientError(c, util.PermissionDeniedError, "你不是该群组成员，无法发送消息")
//			return
//		}
//		tx := dbx.DB.Model(&group_entity.Group{}).
//			Where("id = ? and is_customer_service = ?", req.GroupId, true).
//			First(&group)
//		if tx.Error != nil {
//			util.ClientError(c, util.PermissionDeniedError, "该群组不存在或不是客服群组")
//			return
//		}
//	}
//
//	// 设置消息处理器
//	this.service.WSManager.SetMessageHandler(func(clientID string, message []byte) {
//		// 解析消息
//		var req2 SendMessageReq
//		if err := json.Unmarshal(message, &req); err != nil {
//			log.Printf("消息解析失败: %v", err)
//			return
//		}
//
//		// 验证消息内容
//		if req2.Content == "" {
//			this.service.SendErrorMessage(clientID, "用户内容不能为空")
//			return
//		}
//
//		//// 处理消息发送
//		//if err := this.service.HandleMessageSend(uid, group.ID, req.Content); err != nil {
//		//	this.service.SendErrorMessage(clientID, "消息发送失败: "+err.Error())
//		//	return
//		//}
//		//
//		//// 发送成功响应
//		//response := CustomerServiceResponse{
//		//	GroupID:   group.ID,
//		//	Content:   req.Content,
//		//	UID:       uid,
//		//	Timestamp: time.Now().Unix(),
//		//	Message:   "请耐心等待客服回复，我们会尽快处理您的问题。",
//		//}
//		//if err := this.service.WSManager.SendToClient(clientID, Message{Type: "send_success", Content: response}); err != nil {
//		//	log.Printf("发送成功响应失败: %v", err)
//		//}
//	})
//
//	// 升级为 WebSocket 连接
//	clientID := strconv.Itoa(int(uid))
//	if err := this.service.WSManager.Upgrade(c.Writer, c.Request, clientID); err != nil {
//		log.Printf("WebSocket 升级失败: %v", err)
//		c.JSON(http.StatusBadRequest, gin.H{"error": "WebSocket 升级失败"})
//		return
//	}
//
//	// 订阅 Redis Channel
//	pubsub := this.service.Redis.Subscribe("timerme:group:customer_chat:uid" + clientID)
//	defer pubsub.Close()
//
//	// 监听 Redis 消息并转发给客户端
//	messageChan := pubsub.Channel()
//	for msg := range messageChan {
//		if err := this.service.WSManager.SendToClient(clientID, Message{
//			Type:     MessageTypeFrontSend,
//			Content:  msg.Payload,
//			Username: util.GetUsername(c),
//			Uid:      uid,
//		}); err != nil {
//			log.Printf("发送消息失败: %v", err)
//			break
//		}
//	}
//}
//func (this *Controller) GetHistoryV2(c *gin.Context) {
//	groupId := c.Query("group_id")
//	if groupId == "" {
//		util.ClientError(c, util.QueryParamError, "group_id不能为空")
//		return
//	}
//
//	pagination := util.GetPagination(c, 20)
//	start := (pagination.Page - 1) * pagination.PageSize
//	end := start + pagination.PageSize - 1
//
//	total, err := rdsx.Cache.GetRedis().LLen("timerme:customer_service:history:group:" + groupId).Result()
//	if err != nil {
//		util.ServerError(c, util.DefaultError, "获取历史消息总数失败"+err.Error())
//		return
//	}
//
//	history, err := rdsx.Cache.GetRedis().LRange("timerme:customer_service:history:group:"+groupId, int64(start), int64(end)).Result()
//	if err != nil {
//		util.ServerError(c, util.DefaultError, "获取历史消息失败"+err.Error())
//		return
//	}
//	paginationRes := util.Paginate(history, total, pagination)
//	util.Ok(c, "获取历史消息成功", gin.H{
//		"result": paginationRes,
//	})
//}
//func (this *Controller) GetCustomerServiceGroupList(c *gin.Context) {
//	uid := util.Uid(c)
//	var groups []group_entity.Group
//	tx := dbx.DB.Model(&group_entity.Group{}).
//		Where("is_customer_service = ? and owner_id = ?", true, OfficialOwnerId).
//		Or("is_customer_service = ? and id in (select group_id from group_members where user_id = ?)", true, uid).
//		Find(&groups)
//	if tx.Error != nil {
//		util.ServerError(c, util.ServerError, "获取客服群组列表失败"+tx.Error.Error())
//		return
//	}
//	util.Ok(c, "获取客服群组列表成功", gin.H{
//		"groups": groups,
//	})
//}
