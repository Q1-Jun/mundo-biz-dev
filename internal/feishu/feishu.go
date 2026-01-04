package feishu

import (
	"context"
	"encoding/json"
	"fmt"
	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"
	"github.com/larksuite/oapi-sdk-go/v3/event/dispatcher"
	"github.com/larksuite/oapi-sdk-go/v3/event/dispatcher/callback"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	larkws "github.com/larksuite/oapi-sdk-go/v3/ws"
	"github.com/spf13/viper"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/internal/i"
	"github.com/yuuki798/TimerMe3/internal/model"
	"log"
	"net/http"
	"time"
)

var cstZone *time.Location = time.FixedZone("CST", 8*3600) // 东八区（+8小时）

type Client struct {
	cli       *lark.Client
	wsCli     *larkws.Client
	appId     string
	appSecret string
}

func NewClient(appId, appSecret string) *Client {
	// 硬编码：又不会换，又没机密，干嘛要放配置文件
	var client = lark.NewClient(appId, appSecret,
		lark.WithLogLevel(larkcore.LogLevelDebug),
		lark.WithReqTimeout(3*time.Second),
		lark.WithEnableTokenCache(true),
		lark.WithHelpdeskCredential("id", "token"),
		lark.WithHttpClient(http.DefaultClient))
	feishu := &Client{
		cli:       client,
		appId:     appId,
		appSecret: appSecret,
	}
	go feishu.FeishuConn()
	return feishu
}

func (this *Client) GetClient() *lark.Client {
	return this.cli
}

func (this *Client) SendCard(receiveIdType, receiveId string, pushReq model.FeishuAuditEvent) {
	ALERT_CARD_ID := "AAqdvgOFI96be"

	card := &callback.Card{
		Type: "template",
		Data: &callback.TemplateCard{
			TemplateID: ALERT_CARD_ID,
			TemplateVariable: map[string]interface{}{
				"alarm_time": time.Now().In(cstZone).Format("2006-01-02 15:04:05 (UTC+8)"),
				"type":       pushReq.Type,
				"url":        pushReq.Url,
				"content":    pushReq.Content,
				"title":      pushReq.Title,
				"id":         pushReq.Id, // 用于唯一标识事件
			},
		},
	}

	fmt.Println(time.Now().In(cstZone).Format("2006-01-02 15:04:05 (UTC+8)"))

	content, err := json.Marshal(card)
	if err != nil {
		fmt.Println(err)
		return
	}
	/*
	* 使用发送OpenAPI发送告警卡片，根据传入的receiveIdType不同，可发送到用户单聊或群聊中。你可以在API接口中打开 API 调试台，快速复制调用示例代码
	* Use the Send OpenAPI to send an alarm card. Depending on the value of the incoming receiveIdType, it can be sent to an individual user chat or a group chat. You can open the API debugging console in the API interface and quickly copy the sample code for API calls.
	* https://open.feishu.cn/document/uAjLw4CM/ukTMukTMukTM/reference/im-v1/message/create
	 */

	resp, err := this.cli.Im.Message.Create(context.Background(), larkim.NewCreateMessageReqBuilder().
		ReceiveIdType(receiveIdType).
		Body(larkim.NewCreateMessageReqBodyBuilder().
			MsgType("interactive").
			ReceiveId(receiveId).
			Content(string(content)).
			Build()).
		Build())

	if err != nil {
		fmt.Println(err)
		return
	}
	if !resp.Success() {
		fmt.Println(resp.Code, resp.Msg, resp.RequestId())
		return
	}
	fmt.Println(resp.Data.MessageId)
}
func (this *Client) SendAuditEvent(pushReq model.FeishuAuditEvent) {
	//this.SendCard("chat_id", "oc_42535abce65e2fb2906dcc2b23d7e8b2", pushReq)
	ok := viper.IsSet("feishu.auditChat")
	if !ok {
		log.Println("Feishu audit chat not set, please check your configuration.")
		return
	}
	this.SendCard("chat_id", viper.GetString("feishu.auditChat"), pushReq)

}

func (this *Client) FeishuConn() {
	//app_id := "cli_a8c19b597978500b"
	//app_secret := "Tlsh3cRffio5YqmIQxOwge4nuptytb5r"
	ALERT_RESOLVED_CARD_ID := "AAqdvgOBallJC"

	/**
	 * 注册事件处理器。
	 * Register event handler.
	 */
	eventHandler := dispatcher.NewEventDispatcher("", "").

		/**
		 * 处理卡片按钮点击回调
		 * handle card button click callback
		 * https://open.feishu.cn/document/uAjLw4CM/ukzMukzMukzM/feishu-cards/card-callback-communication
		 */
		OnP2CardActionTrigger(func(ctx context.Context, event *callback.CardActionTriggerEvent) (*callback.CardActionTriggerResponse, error) {
			fmt.Printf("[ OnP2CardActionTrigger access ], data: %s\n", larkcore.Prettify(event))
			/**
			 * 通过 action 区分不同按钮点击，你可以在卡片搭建工具配置按钮的action。此处处理用户点击了欢迎卡片中的发起告警按钮
			 * Use action to distinguish different buttons. You can configure the action of the button in the card building tool.
			 * Here, handle the situation where the user clicks the "Initiate Alarm" button on the welcome card.
			 */
			//if event.Event.Action.Value["action"] == "send_alarm" {
			//	/*
			//	 * 响应回调请求，保持卡片原内容不变
			//	 * Respond to the callback request and keep the original content of the card unchanged.
			//	 */
			//	sendCard(client, "open_id", event.Event.Operator.OpenID)
			//	return &callback.CardActionTriggerResponse{}, nil
			//}
			/**
					* 通过 action 区分不同按钮， 你可以在卡片搭建工具配置按钮的action。此处处理用户点击了告警卡片中的已处理按钮
			    	* Use action to distinguish different buttons. You can configure the action of the button in the card building tool.
					 * Here, handle the scenario where the user clicks the "Mark as resolved" button on the alarm card.
			*/
			var operation string
			notes := ""
			if event.Event.Action.Value["action"] == "complete" {
				ok := this.AuditOk(event.Event.Action.Value["type"].(string), event.Event.Action.Value["id"].(string))
				if !ok {
					log.Println("通过审核失败")
				}
				operation = "通过"
				/*
				 * 读取告警卡片中用户填写的备注文本信息
				 * Read the note text information filled in by the user in the alarm card.
				 */
				if event.Event.Action.FormValue != nil {
					if n, ok := event.Event.Action.FormValue["notes_input"]; ok {
						if str, ok := n.(string); ok {
							notes = str
						} else {
							notes = fmt.Sprintf("%v", n)
						}
					}
				}
			}
			if event.Event.Action.Value["action"] == "reject" {
				ok := this.AuditNo(event.Event.Action.Value["type"].(string), event.Event.Action.Value["id"].(string))
				if !ok {
					log.Println("拒绝审核失败")
				}
				operation = "拒绝"
				// 执行拒绝
				if event.Event.Action.FormValue != nil {
					if n, ok := event.Event.Action.FormValue["notes_input"]; ok {
						if str, ok := n.(string); ok {
							notes = str
						} else {
							notes = fmt.Sprintf("%v", n)
						}
					}
				}
			}

			card := callback.CardActionTriggerResponse{
				Toast: &callback.Toast{
					Type:    "info",
					Content: "已处理完成！",
					I18nContent: map[string]string{
						"zh_cn": "已处理完成！",
						"en_us": "Resolved!",
					},
				},
				Card: &callback.Card{
					Type: "template",
					Data: &callback.TemplateCard{
						TemplateID: ALERT_RESOLVED_CARD_ID,
						TemplateVariable: map[string]interface{}{
							"alarm_time":    event.Event.Action.Value["time"],
							"open_id":       event.Event.Operator.OpenID,
							"complete_time": time.Now().In(cstZone).Format("2006-01-02 15:04:05 (UTC+8)"),
							"notes":         notes,
							"operation":     operation,
							"type":          event.Event.Action.Value["type"].(string),
							"url":           event.Event.Action.Value["url"].(string),
							"title":         event.Event.Action.Value["title"].(string) + operation,
							"id":            event.Event.Action.Value["id"].(string), // 用于唯一标识事件
							"content":       event.Event.Action.Value["content"].(string),
						},
					},
				},
			}
			return &card, nil
		})

	/**
	 * 启动长连接，并注册事件处理器。
	 * Start long connection and register event handler.
	 * https://open.feishu.cn/document/server-docs/event-subscription-guide/event-subscription-configure-/request-url-configuration-case#d286cc88
	 */
	this.wsCli = larkws.NewClient(this.appId, this.appSecret,
		larkws.WithEventHandler(eventHandler),
		larkws.WithLogLevel(larkcore.LogLevelDebug),
	)
	err := this.wsCli.Start(context.Background())
	if err != nil {
		panic(err)
	}
}

func (this *Client) AuditNo(auditType, id string) bool {
	log.Printf("审核拒绝: type=%s, id=%s\n", auditType, id)
	if auditType == "question" {
		cnt := dbx.DB.Model(&model.QuestionPost{}).Where("id = ?", id).Update("status", "rejected").RowsAffected
		if cnt == 0 {
			log.Println("审核拒绝失败，未找到对应的帖子")
			return false
		} else {
			log.Printf("审核拒绝成功，更新了 %d 条记录\n", cnt)
		}
	}
	return true

}
func (this *Client) AuditOk(auditType, id string) bool {
	log.Printf("审核通过: type=%s, id=%s\n", auditType, id)
	if auditType == "question" {
		cnt := dbx.DB.Model(&model.QuestionPost{}).Where("id = ?", id).Update("status", "approved").RowsAffected
		if cnt == 0 {
			log.Println("审核通过失败，未找到对应的帖子")
			return false
		} else {
			log.Printf("审核通过成功，更新了 %d 条记录\n", cnt)
		}
	}
	return true
}

var _ i.IfeishuClient = (*Client)(nil)
