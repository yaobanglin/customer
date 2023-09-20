package handler

import (
	"customer/client/bridge"
	"customer/client/conf"
	"customer/client/transfer"
	"customer/message"
	"strings"

	"github.com/jander/golog/logger"
)

type EnvInfo struct {
	WXVersion     string `json:"wx_version"`
	WXBaseAddress uint64 `json:"wx_base_address"`
	IsLogin       int32  `json:"is_login"`
	Slef          string `json:"self"`
	Pid           int32  `json:"pid"`
}

func initHandler(_type int, data *EnvInfo) {
	logger.Debug("initHandler", *data)
	if strings.EqualFold(data.WXVersion, "3.7.0.30") {
		bridge.Reqeust(message.HookType, nil)
		conf.Conf().Pid = data.Pid
		go startCheckEnv()
		transfer.WechatInit()
	}
}

func init() {
	gHandlers[message.InitType] = &jsonHandler[EnvInfo]{next: initHandler}
}
