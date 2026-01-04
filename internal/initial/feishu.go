package initial

import (
	"github.com/spf13/viper"
	"github.com/yuuki798/TimerMe3/internal/i"
	"log"
)
import "github.com/yuuki798/TimerMe3/internal/feishu"

func InitFeishuClientGlobal() {
	err := check()
	if err != nil {
		log.Println("飞书配置检查失败:", err)
		return
	}
	appId := viper.GetString("feishu.appId")
	appSecret := viper.GetString("feishu.appSecret")
	i.FeishuClientGlobal = feishu.NewClient(appId, appSecret)
	if i.FeishuClientGlobal == nil {
		log.Println("飞书启动失败")
	}
}
