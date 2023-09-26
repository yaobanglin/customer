package websocket

import (
	"customer/client/conf"
	"customer/client/websocket/handler"
	"customer/message"
	"customer/utils"
	"encoding/base64"
	"net/http"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
	"github.com/jander/golog/logger"
)

type WebSocketClientManager struct {
	conn        *websocket.Conn
	host        string
	path        string
	sendMsgChan chan []byte
	recvMsgChan chan []byte
	isAlive     bool
	isClose     bool
	timeout     int
	account     string
	actTime     int64
}

func NewWsClientManager(host, path string, timeout int) *WebSocketClientManager {
	sendChan := make(chan []byte, 200)
	recvChan := make(chan []byte, 100)
	client := &WebSocketClientManager{
		host:        host,
		path:        path,
		conn:        nil,
		sendMsgChan: sendChan,
		recvMsgChan: recvChan,
		isAlive:     false,
		timeout:     timeout,
		isClose:     false,
	}
	return client
}

func (wsc *WebSocketClientManager) Start(account string) {
	defer utils.RecoverListen("ws->Start")
	wsc.account = account
	wsc.isClose = false
	go wsc.recvPoll()
	for !wsc.isClose {
		wsc.connect()
		if wsc.isAlive {
			wsc.initPacket()
			go wsc.sendMsgThread()
			wsc.readMsgThread()
		} else {
			time.Sleep(time.Second * time.Duration(wsc.timeout))
		}
	}
}

func (wsc *WebSocketClientManager) Close() {
	defer utils.RecoverListen("ws->Close")
	if wsc.isAlive {
		for len(wsc.sendMsgChan) > 0 {
			time.Sleep(time.Second)
		}
		wsc.conn.WriteMessage(websocket.CloseMessage, nil)
		// wsc.conn.Close()
	}
	wsc.isClose = true
	wsc.isAlive = false
}
func (wsc *WebSocketClientManager) SendMessage(msg []byte) {
	wsc.sendMsgChan <- msg
}

func (wsc *WebSocketClientManager) recvPoll() {
	defer utils.RecoverListen("ws->recvPoll")
	for !wsc.isClose {
		bytes, ok := <-wsc.recvMsgChan
		if ok {
			msg, err := message.UnmarshalWebSocketPacket(bytes)
			if err != nil {
				logger.Error("recvPoll", err.Error())
				continue
			}
			logger.Debug("recvPoll", msg.Type, len(msg.D))
			err = handler.Handler(msg)
			if err != nil {
				logger.Error("handler.Handler", err)
			}
		}
	}
}

func (wsc *WebSocketClientManager) initPacket() {
	if len(wsc.account) > 0 {
		mac, _ := utils.GetMac()
		datas, _ := message.BuilderWebSocketInitToken(mac, wsc.account, 1)
		datas, _ = message.BuilderWebSocketPacket(message.InitType, datas)
		wsc.writeMessage(websocket.BinaryMessage, datas)
	}
}

func (wsc *WebSocketClientManager) readMsgThread() {
	defer utils.RecoverListen("ws->readMsgThread")
	for !wsc.isClose && wsc.isAlive {
		_type, msg, err := wsc.conn.ReadMessage()
		if err != nil {
			logger.Error("websocket ReadMessage:", err)
			wsc.isAlive = false
			return
		}
		wsc.actTime = time.Now().Unix()
		if _type == websocket.BinaryMessage {
			wsc.recvMsgChan <- msg
		}
	}
}

func (wsc *WebSocketClientManager) connect() {
	defer utils.RecoverListen("ws->connect")
	wsc.isAlive = false
	var err error
	var u *url.URL
	u, err = url.Parse(wsc.host + wsc.path)
	if err != nil {
		logger.Error("websocket url Parse:", err)
		return
	}
	logger.Debug("websocket connecting", u)
	header := http.Header{}
	mac, _ := utils.GetMac()
	datas, _ := message.BuilderWebSocketConnectToken(mac, conf.Conf().Type)
	if err == nil {
		header.Add("x-token", base64.StdEncoding.EncodeToString(datas))
	}
	wsc.conn, _, err = websocket.DefaultDialer.Dial(u.String(), header)
	if err != nil {
		logger.Error("websocket err:", err)
		return
	}
	logger.Debug("websocket connecting ok")
	wsc.actTime = time.Now().Unix()
	wsc.conn.SetPongHandler(func(appData string) error {
		wsc.actTime = time.Now().Unix()
		return nil
	})
	wsc.conn.SetCloseHandler(func(code int, text string) error {
		logger.Warn("Close ", code, text)
		wsc.isAlive = false
		return nil
	})
	wsc.isAlive = true
}

func (wsc *WebSocketClientManager) writeMessage(messageType int, data []byte) error {
	err := wsc.conn.WriteMessage(messageType, data)
	if err != nil {
		logger.Error("websocker write:", err)
		wsc.isAlive = false
	}
	return err
}

// 发送消息到服务端
func (wsc *WebSocketClientManager) sendMsgThread() {
	defer utils.RecoverListen("ws->sendMsgThread", func() {
		wsc.isAlive = false
		if wsc.conn != nil {
			wsc.conn.Close()
		}
	})
	for !wsc.isClose && wsc.isAlive {
		select {
		case msg, ok := <-wsc.sendMsgChan:
			if ok {
				if !wsc.isAlive {
					wsc.sendMsgChan <- msg
					return
				}
				err := wsc.writeMessage(websocket.BinaryMessage, msg)
				if err != nil {
					wsc.sendMsgChan <- msg
					return
				}
			}
		case <-time.After(time.Duration(wsc.timeout*2) * time.Second):
			if !wsc.isClose && wsc.isAlive {
				if time.Now().Unix()-wsc.actTime > int64(wsc.timeout*4) {
					logger.Warn("client timeout", time.Now().Unix()-wsc.actTime)
					return
				}
				err := wsc.writeMessage(websocket.PingMessage, []byte(""))
				if err != nil {
					return
				}
			}
		}
	}
}
