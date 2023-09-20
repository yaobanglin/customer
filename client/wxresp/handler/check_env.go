package handler

import (
	"customer/client/bridge"
	"customer/client/transfer"
	"customer/message"
	"time"
)

var isLogin = int32(0)

func checkEnv(_type int, data *EnvInfo) {
	if data.IsLogin != isLogin {
		isLogin = data.IsLogin
		// logger.Debug("checkEnv", *data)
		if isLogin == 0 {
			transfer.WechatLogout()
		} else {
			transfer.WechatLogin(data.Slef)
		}
	}
}

func startCheckEnv() {
	for {
		// bridge.Reqeust(message.CheckEnvType, nil)
		if bridge.HasWXLogin() != isLogin {
			isLogin = bridge.HasWXLogin()
			if isLogin == 0 {
				transfer.WechatLogout()
			} else {
				transfer.WechatLogin(bridge.GetSelfAccount())
			}
		}
		time.Sleep(5 * time.Second)
	}
}

func init() {
	gHandlers[message.CheckEnvType] = &jsonHandler[EnvInfo]{next: checkEnv}
}
