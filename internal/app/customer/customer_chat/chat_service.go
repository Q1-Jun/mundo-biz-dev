package customer_chat

//
//import (
//	"github.com/redis/go-redis/v9"
//	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
//	"github.com/yuuki798/TimerMe3/core/ginx/rdsx"
//	"github.com/yuuki798/TimerMe3/internal/app/friend_group/group/group_entity"
//	"github.com/yuuki798/TimerMe3/internal/util/wsutil"
//	"gorm.io/gorm"
//	"log"
//	"strconv"
//	"time"
//)
//
//type Service struct {
//	DB        *gorm.DB
//	Redis     *redis.Client
//	WSManager *wsutil.WebSocketManager // 添加 WebSocket 管理器
//}
//
//func NewService(db *gorm.DB, redis *redis.Client, wsManager *wsutil.WebSocketManager) *Service {
//	return &Service{
//		DB:        db,
//		Redis:     redis,
//		WSManager: wsManager,
//	}
//}
//
//func (this *Service) GetOrCreateCustomerServiceGroup(uid uint) (*group_entity.Group, error) {
//	var group group_entity.Group
//	tx := dbx.DB.Model(&group_entity.Group{}).Where("is_customer_service = ? and name=?", true, CustomerServiceGroupNamePrefix+strconv.Itoa(int(uid))).
//		FirstOrCreate(&group, group_entity.Group{
//			OwnerID:           OfficialOwnerId,
//			Name:              CustomerServiceGroupNamePrefix + strconv.Itoa(int(uid)),
//			IsCustomerService: true,
//			Announcement:      "你好👋，欢迎来到个人客服群组，请在这里提出你的问题，我们会尽快回复你。",
//			CustomerId:        uid,
//		})
//	if tx.Error != nil {
//		log.Println("创建客服群组失败:", tx.Error)
//		return nil, tx.Error
//	}
//	return &group, nil
//}
//
//// 辅助函数：处理消息发送
//func (this *Service) HandleMessageSend(uid, groupID uint, content string) error {
//	// 先发布消息
//	if err := rdsx.Cache.GetRedis().Publish("group:customer_service:uid"+strconv.Itoa(int(uid)), content).Err(); err != nil {
//		return err
//	}
//
//	// 再存到list
//	if err := rdsx.Cache.GetRedis().RPush("group:customer_service:history:group"+strconv.Itoa(int(groupID)), content).Err(); err != nil {
//		return err
//	}
//
//	// 设置过期时间为7天
//	if err := rdsx.Cache.GetRedis().Expire("group:customer_service:history:group"+strconv.Itoa(int(groupID)), 7*24*time.Hour).Err(); err != nil {
//		return err
//	}
//
//	return nil
//}
//
//// 辅助函数：发送错误消息
//func (this *Service) SendErrorMessage(clientID string, msg string) {
//	err := this.WSManager.SendToClient(clientID, Message{
//		Type:    "error",
//		Content: msg,
//	})
//	if err != nil {
//		log.Printf("发送错误消息失败: %v", err)
//	}
//}
//
//func IsGroupMember(uid uint, groupId uint) bool {
//	var groupMember group_entity.GroupMember
//	tx := dbx.DB.Model(&group_entity.GroupMember{}).
//		Where("group_id = ? and user_id = ?", groupId, uid).
//		First(&groupMember)
//	if tx.Error != nil {
//		return false // 不是群成员
//	}
//	return true // 是群成员
//}
