package initial

import (
	"errors"
	"github.com/spf13/viper"
)

func check() error {
	var checks []string
	// 手动配置检查项
	checks = []string{
		"feishu.appId",
		"feishu.appSecret",
	}
	for _, x := range checks {
		if !viper.IsSet(x) {
			return errors.New("配置项 " + x + " 未设置")
		}
	}
	return nil
}
