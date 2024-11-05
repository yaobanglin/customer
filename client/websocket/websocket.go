package websocket

import (
	"customer/client/conf"
	"customer/client/websocket/handler"
	"customer/message"
	"customer/utils"
	"encoding/base64"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/jander/golog/logger"
)

var UserAgent = "robot-client/1.0.0"

func SetUserAgent(userAgent string) {
	UserAgent = userAgent
}

type WebSocketClientManager struct {
	conn        *websocket.Conn
	host        string
	path        string
	sendMsgChan chan []byte
	recvMsgChan chan []byte
	isAlive     bool
	isStop      bool
	timeoutSec  time.Duration
	account     string
	mutex       *sync.Mutex
	activeTime  time.Time
}

func NewWsClientManager(host, path string, timeoutSec int) *WebSocketClientManager {
	sendChan := make(chan []byte, 200)
	recvChan := make(chan []byte, 100)
	client := &WebSocketClientManager{
		host:        host,
		path:        path,
		conn:        nil,
		sendMsgChan: sendChan,
		recvMsgChan: recvChan,
		isAlive:     false,
		timeoutSec:  time.Duration(timeoutSec) * time.Second,
		isStop:      false,
		mutex:       &sync.Mutex{},
	}
	return client
}

func (wsc *WebSocketClientManager) SetHost(host string) {
	wsc.host = host
}
func (wsc *WebSocketClientManager) Start(account string) {
	defer utils.RecoverListen("ws->Start")
	wsc.account = account
	wsc.isStop = false
	go wsc.recvPoll()
	for !wsc.isStop {
		wsc.connect()
		if wsc.isAlive {
			wsc.initPacket()
			time.Sleep(time.Second / 2)
			go wsc.sendMsgThread()
			wsc.readMsgThread()
			time.Sleep(time.Second / 2)
		} else {
			time.Sleep(wsc.timeoutSec)
		}
	}
}

func (wsc *WebSocketClientManager) Close() {
	defer utils.RecoverListen("ws->Close")
	if wsc.isAlive {
		for len(wsc.sendMsgChan) > 0 {
			time.Sleep(time.Second)
		}
		wsc.writeMessage(websocket.CloseMessage, nil)
		// wsc.conn.Close()
	}
	wsc.isStop = true
	wsc.isAlive = false
}
func (wsc *WebSocketClientManager) SendMessage(msg []byte) {
	wsc.sendMsgChan <- msg
}

func (wsc *WebSocketClientManager) recvPoll() {
	defer utils.RecoverListen("ws->recvPoll")
	for !wsc.isStop {
		select {
		case bytes := <-wsc.recvMsgChan:
			msg, err := message.UnmarshalWebSocketPacket(bytes)
			if err != nil {
				logger.Error("recvPoll", err.Error())
			}
			logger.Debug("recvPoll", msg.Type, len(msg.D))
			data, err := handler.Handler(msg)
			if err != nil {
				logger.Error("handler.Handler", err)
			}
			if data != nil && len(data) > 0 {
				wsc.SendMessage(data)
			}
			break
		case <-time.After(wsc.timeoutSec):
			if wsc.isAlive && wsc.activeTime.Before(time.Now()) {
				logger.Warn("timeout", time.Now().Unix(), wsc.activeTime.Unix())
				wsc.isAlive = false
			}
			break
		}

	}
}

func (wsc *WebSocketClientManager) initPacket() {
	if len(wsc.account) > 0 {
		mac, _ := utils.GetMac()
		datas, _ := message.BuilderWebSocketInitToken(mac, wsc.account, 1, conf.Conf().Pid)
		datas, _ = message.BuilderWebSocketPacket(message.InitType, datas)
		wsc.writeMessage(websocket.BinaryMessage, datas)
	}
}

func (wsc *WebSocketClientManager) readMsgThread() {
	defer utils.RecoverListen("ws->readMsgThread", func() {
		wsc.isAlive = false
		if wsc.conn != nil {
			wsc.conn.Close()
		}
	})
	for wsc.isAlive {
		_type, msg, err := wsc.conn.ReadMessage()
		if err != nil {
			if wsc.isAlive {
				logger.Error("ReadMessage:", err)
			}
			wsc.isAlive = false
			return
		}
		wsc.setActiveTime()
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
	logger.Debug("connecting", u)
	header := http.Header{
		"User-Agent": {UserAgent},
	}
	mac, _ := utils.GetMac()
	datas, _ := message.BuilderWebSocketConnectToken(mac, conf.Conf().Type, conf.Conf().Pid)
	if err == nil {
		header.Add("x-token", base64.StdEncoding.EncodeToString(datas))
	}
	wsc.conn, _, err = websocket.DefaultDialer.Dial(u.String(), header)
	if err != nil {
		logger.Error("websocket err:", err)
		return
	}
	wsc.isAlive = true
	wsc.setActiveTime()
	logger.Debug("connecting ok")
	wsc.conn.SetPongHandler(func(appData string) error {
		wsc.setActiveTime()
		return nil
	})
	wsc.conn.SetCloseHandler(func(code int, text string) error {
		logger.Warn("Close ", code, text)
		wsc.isAlive = false
		return nil
	})
}

func (wsc *WebSocketClientManager) setActiveTime() {
	wsc.activeTime = time.Now().Add(wsc.timeoutSec * 6)
}

func (wsc *WebSocketClientManager) writeMessage(messageType int, data []byte) error {
	wsc.mutex.Lock()
	defer wsc.mutex.Unlock()
	wsc.conn.SetWriteDeadline(time.Now().Add(wsc.timeoutSec * 2))
	err := wsc.conn.WriteMessage(messageType, data)
	if err != nil {
		logger.Error("websocker write:", err)
		wsc.isAlive = false
	} else {
		wsc.setActiveTime()
	}
	return err
}

// 发送消息到服务端
func (wsc *WebSocketClientManager) sendMsgThread() {
	conn := wsc.conn
	defer utils.RecoverListen("ws->sendMsgThread", func() {
		conn.Close()
	})
	for wsc.isAlive && conn == wsc.conn {
		var msg []byte
		var msgType int
		select {
		case msg = <-wsc.sendMsgChan:
			msgType = websocket.BinaryMessage
			break
		case <-time.After(wsc.timeoutSec):
			msg = nil
			msgType = websocket.PingMessage
			break
		}
		if !(wsc.isAlive && conn == wsc.conn) {
			if msgType == websocket.BinaryMessage {
				wsc.sendMsgChan <- msg
			}
			return
		}
		err := wsc.writeMessage(msgType, msg)
		if err != nil {
			if msgType == websocket.BinaryMessage {
				wsc.sendMsgChan <- msg
			}
			return
		}
	}
}
