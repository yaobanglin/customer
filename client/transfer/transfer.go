package transfer

import (
	"customer/client/conf"
	"customer/client/websocket"
	"customer/message"

	"github.com/jander/golog/logger"
)

func SendWebSocket(_type int32, data any) error {
	bytes, err := message.BuilderWebSocketPacket(_type, data)
	if err != nil {
		return err
	}
	gWebSocket.SendMessage(bytes)
	return nil
}

func WechatInit() {

}

func WechatLogout() {
	logger.Info("WechatLogout")
	gWebSocket.Close()
}

func WechatLogin(account string) {
	logger.Info("WechatLogin", account)
	gWebSocket.SetHost(conf.Conf().WS.Host)
	go gWebSocket.Start(account)
}

var gWebSocket *websocket.WebSocketClientManager

func init() {
	gWebSocket = websocket.NewWsClientManager(conf.Conf().WS.Host, conf.Conf().WS.Path, conf.Conf().WS.Timeout)
}
