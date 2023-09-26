package main

import (
	"customer/client/bridge"
	"customer/client/conf"
	"customer/client/transfer"
	"customer/client/wxresp"
	"customer/message"
	"customer/timer"
	"customer/utils"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jander/golog/logger"
)

func init() {
	logger.Console.SetOutput(os.Stdout)
	if len(conf.Conf().Path) > 0 {
		path := fmt.Sprintf("%slibclient.log", conf.Conf().Path)
		utils.EnsureDirExist(path)
		logger.SetHandlers(logger.NewFileHandler(path))
	}
	bridge.Init(wxresp.Handler)

	timer.AddFunc("0 0 23 * * ?", func() {
		t := time.Now()
		path := fmt.Sprintf("%sresource%c%d-%02d", conf.Conf().Path, os.PathSeparator, t.Year(), t.Month()-1)
		os.RemoveAll(path)
	})

}

func main() {
	transfer.WechatInit()
	transfer.WechatLogin("yaobanglin1")
	ch := make(chan os.Signal)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	time.Sleep(5 * time.Second)
	transfer.SendWebSocket(message.ChatType, &message.RecvChatMessage{
		SendChatMessage: message.SendChatMessage{
			Type:    message.ChatTextType,
			From:    "19388042421@chatroom",
			Message: "-A 100*11 ssss",
		},
		Self:      "yaobanglin1",
		IsSend:    0,
		Sender:    "yaobanglin",
		Msgid:     time.Now().Unix(),
		Timestamp: int(time.Now().Unix()),
	})
	logger.Info("go a signal", <-ch)
}
