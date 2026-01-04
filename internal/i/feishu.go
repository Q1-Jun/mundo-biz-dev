package i

import (
	"github.com/yuuki798/TimerMe3/internal/model"
)

type IfeishuClient interface {
	SendAuditEvent(pushReq model.FeishuAuditEvent)
}

var FeishuClientGlobal IfeishuClient
