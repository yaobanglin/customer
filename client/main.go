//go:build wxchat

package main

import (
	"customer/client/bridge"
	"customer/client/conf"
	"customer/client/websocket"
	"customer/client/wxresp"
	"customer/timer"
	"customer/utils"
	"fmt"
	"os"
	"time"

	"github.com/jander/golog/logger"
)

var version = "1.0.0"

func init() {
	logger.Console.SetOutput(os.Stdout)
	logger.SetLevel(logger.Level(conf.Conf().Log.Level))
	if conf.Conf().Log.Mode == 0 && len(conf.Conf().Path) > 0 {
		path := fmt.Sprintf("%slibclient.log", conf.Conf().Path)
		utils.EnsureDirExist(path)
		logger.SetHandlers(logger.NewFileHandler(path))
	}
	userAgent := "robot-client/" + version
	websocket.SetUserAgent(userAgent)
	logger.Info(userAgent)
	bridge.Init(wxresp.Handler)

	timer.AddFunc("0 0 23 * * ?", func() {
		t := time.Now()
		path := fmt.Sprintf("%sresource%c%d-%02d", conf.Conf().Path, os.PathSeparator, t.Year(), t.Month()-1)
		os.RemoveAll(path)
	})

}

func main() {
	// transfer.WechatInit()
	// transfer.WechatLogin("yaobanglin")
	// ch := make(chan os.Signal)
	// signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	// time.Sleep(5 * time.Second)
	// transfer.SendWebSocket(message.ChatType, &message.RecvChatMessage{
	// 	SendChatMessage: message.SendChatMessage{
	// 		Type:    message.ChatTextType,
	// 		From:    "34586886972@chatroom",
	// 		Message: "+sss 200*1.27#XX4ZFT",
	// 	},
	// 	Self:      "yaobanglin",
	// 	IsSend:    0,
	// 	Sender:    "yaobanglin",
	// 	Msgid:     time.Now().Unix(),
	// 	Timestamp: int(time.Now().Unix()),
	// })
	// logger.Info("go a signal", <-ch)
}
