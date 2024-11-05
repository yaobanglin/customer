//go:build whatsapp

package main

import (
	"customer/client/conf"
	"customer/client/transfer"
	"customer/client/websocket"
	"customer/utils"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jander/golog/logger"
)

var version = "1.0.0"

func main() {
	logger.Console.SetOutput(os.Stdout)
	conf.Conf().WS.Host = utils.EnvString("WHATSAPP_SERVER_HOST", "ws://8.217.107.175") // "ws://8.217.107.175"
	userAgent := "robot-client/" + version
	websocket.SetUserAgent(userAgent)
	transfer.WechatInit()
	// os.Setenv("WHATSAPP_ACCOUNT", "wxid_c5s2xzmpe8or12")
	account := utils.EnvString("WHATSAPP_ACCOUNT", "")
	if len(account) == 0 {
		return
	}
	transfer.WechatLogin(account)
	r := gin.Default()
	HttpInit(&r.RouterGroup)
	r.Run(":80")

}
