package internal_message

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	gatewaySdk "github.com/trancecho/mundo-gateway-sdk"
	pb "github.com/trancecho/mundo-proto-sdk/message/v1"
	"github.com/yuuki798/TimerMe3/internal/util"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"log"
)

type Controller struct {
	*gatewaySdk.Client
	messageServiceClient pb.MessageServiceClient
	Conn                 *grpc.ClientConn
}

func NewController() *Controller {
	return &Controller{
		Client: gatewaySdk.NewClient("http://localhost:12388"),
	}
}

func (this *Controller) init() {
	target, err := this.GetTarget("internal_message_grpc")
	if err != nil {
		log.Println("get target error:", err)
	}
	conn, err := grpc.NewClient(target, grpc.WithInsecure())
	if err != nil {
		log.Println("get grpc client error:", err)
	}
	this.Conn = conn
	this.messageServiceClient = pb.NewMessageServiceClient(conn)
}

func (this *Controller) close() {
	if this.Conn != nil {
		err := this.Conn.Close()
		if err != nil {
			log.Println("close grpc client error:", err)
		}
	}
}

func (this *Controller) SendMessage(c *gin.Context) {
	this.init()
	defer this.close()
	var req pb.SendMessageRequest
	c.ShouldBindJSON(&req)
	if req.Receiver == "" || req.Content == "" {
		util.ClientError(c, util.QueryParamError, "receiver or content is empty")
		return
	}
	//token
	md := metadata.New(map[string]string{
		"authorization": c.Request.Header.Get("Authorization"),
	})
	ctx := metadata.NewOutgoingContext(c, md)

	resp, err := this.messageServiceClient.SendMessage(ctx, &pb.SendMessageRequest{
		Receiver: req.Receiver,
		Content:  req.Content,
	})
	if resp == nil {
		log.Println("send message error:", err)
		util.ServerError(c, util.DefaultError, "send message error:"+err.Error())
		return
	}
	json.Marshal(resp)
	util.Ok(c, "", gin.H{
		"message_id": resp.MessageId,
	})
}
