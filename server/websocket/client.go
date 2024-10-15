package websocket

import (
	"bytes"
	"customer/message"
	"customer/model"
	"customer/server/biz"
	"customer/server/websocket/handler"
	"customer/utils"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/jander/golog/logger"
)

var pongWait = 30 * time.Second

type client struct {
	conn      *websocket.Conn
	header    http.Header
	account   string
	token     *message.Token
	remoteIp  string
	mutex     *sync.Mutex
	clientId  int64
	accountId int64
}

func NewClient(conn *websocket.Conn, header http.Header, token *message.Token, id int64, remoteIp string) *client {
	return &client{
		conn:      conn,
		header:    header,
		token:     token,
		remoteIp:  remoteIp,
		mutex:     &sync.Mutex{},
		clientId:  id,
		accountId: 0,
	}
}

func (c *client) Handler(datas []byte) error {
	msg, err := message.UnmarshalWebSocketPacket(datas)
	if err != nil {
		return err
	}
	if msg.Type == message.InitType {
		return c.handlerInitToken(msg)
	}
	if !c.hasInit() {
		return errors.New("not init")
	}
	routine_pool.Submit(func() {
		err = handler.Handler(c.accountId, msg)
		if err != nil {
			logger.Error(c, "handler.Handler", err)
		}
	})
	return nil
}

func (c *client) SendMsg(msg interface{}) bool {
	bytes := msg.([]byte)
	if bytes == nil {
		return false
	}
	return c.writeMessage(websocket.BinaryMessage, bytes)
}

func (c *client) poll() {
	defer utils.RecoverListen("client poll", func() {
		if gClientMgr.Remove(c) {
			biz.ClientAccountOffline(c.accountId)
		}
		logger.Warn(c, c.account, "close connection to ", c.remoteIp)
		c.conn.Close()
	})
	c.setReadDeadline()
	c.conn.SetPingHandler(func(appData string) error {
		appData = fmt.Sprintf(`{"now":%d}`, time.Now().Unix())
		err := c.conn.WriteControl(websocket.PongMessage, []byte(appData), time.Now().Add(pongWait))
		if err != nil {
			logger.Error(c, c.account, "PongMessage", appData, err)
		} else {
			c.setReadDeadline()
		}
		return nil
	})
	// c.conn.SetCloseHandler(func(code int, text string) error {
	// 	gClientMgr.Remove(c)
	// 	c.conn.WriteControl(websocket.CloseMessage, nil, time.Now().Add(pongWait))
	// 	return nil
	// })
	c.recvMessage()
}

func (c *client) setReadDeadline() {
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
}

func (c *client) sendClose(desc string) {
	logger.Warn(c, c.account, "close", desc)
	c.conn.WriteMessage(websocket.CloseMessage, []byte(desc))
}

func (c *client) handlerInitToken(msg *message.Message) error {
	token, err := message.UnmarshalWebSocketToken(msg.D)
	if err != nil {
		return err
	}
	if !bytes.EqualFold(token.M, c.token.M) {
		return fmt.Errorf("token error")
	}
	if !strings.EqualFold(token.Method, "init") {
		return fmt.Errorf("token type error: %s", token.Method)
	}
	clientAccount := biz.ClientAccountFindByUniqueId(token.Account)
	if clientAccount == nil ||
		clientAccount.Status == model.ClientAccountStatusDisable {
		return fmt.Errorf("Unauthorized account: %s %v", token.Account, clientAccount)
	}
	biz.ClientAccountOnline(clientAccount.Id)
	c.accountId = clientAccount.Id
	c.account = token.Account
	c.token = token
	c.token.T = int32(clientAccount.Type)
	logger.Info(c, utils.FormatMac(c.token.M), c.remoteIp, "init ", c.account)
	gClientMgr.Put(c)
	bytes, _ := message.BuilderWebSocketPacket(message.ConfigType, message.ClientConfig{
		ChatMsgRegexps: message.ChatMsgRegexps,
	})
	c.SendMsg(bytes)
	bytes, _ = message.BuilderWebSocketPacket(message.SelfInfoType, nil)
	c.SendMsg(bytes)
	return nil
}

func (c *client) Key() string {
	return c.account
}

func (c *client) hasInit() bool {
	return len(c.account) > 0
}

func (c *client) recvMessage() {
	for {
		_type, datas, err := c.conn.ReadMessage()
		if err != nil {
			c.sendClose(err.Error())
			return
		}
		c.setReadDeadline()
		if _type != websocket.BinaryMessage {
			logger.Warn(c, c.account, "messageType", _type)
			continue
		}
		err = c.Handler(datas)
		if err != nil {
			c.sendClose(err.Error())
			return
		}
	}
}

func (c *client) writeMessage(messageType int, data []byte) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	len := len(data)
	end := math.Min(float64(len), float64(200))
	logger.Debug(c, "writeMessage", "accountId: ", c.accountId, "account: ", c.account, fmt.Sprintf("data(%d): ", len), data[:int(end)])
	err := c.conn.WriteMessage(messageType, data)
	if err != nil {
		c.sendClose(err.Error())
		return false
	}
	return true
}
