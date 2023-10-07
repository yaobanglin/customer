package websocket

import (
	"customer/message"
	"customer/model"
	"customer/server/biz"
	"customer/utils"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/jander/golog/logger"
)

var upGrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func decodeToken(c *gin.Context) (token *message.Token, auth *model.ClientAuth, ok bool) {
	ok = false
	x_token := strings.TrimSpace(c.GetHeader("x-token"))
	if len(x_token) == 0 {
		c.AbortWithStatus(http.StatusBadRequest)
		logger.Warn(c.ClientIP(), "token empty")
		return
	}
	datas, err := base64.StdEncoding.DecodeString(x_token)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		logger.Error(c.ClientIP(), "token DecodeString", err)
		return
	}
	token, err = message.UnmarshalWebSocketToken(datas)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		logger.Error(c.ClientIP(), "token UnmarshalWebSocketToken", err)
		return
	}
	if !strings.EqualFold(token.Method, "connect") {
		c.AbortWithStatus(http.StatusBadRequest)
		logger.Error(c.ClientIP(), "token type error:", token.T)
		return
	}
	mac := utils.FormatMac(token.M)
	auth = biz.ClientAuthByUniqueId(mac)
	if auth == nil || auth.Status == model.ClientStatusDisable {
		logger.Warn(c.ClientIP(), "token ", mac, token.Pid, "Unauthorized")
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	ok = true
	return
}

func WXChatHandler(c *gin.Context) {
	token, auth, ok := decodeToken(c)
	if !ok {
		// logger.Error("decodeToken error")
		return
	}
	ws, err := upGrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		if ws != nil {
			ws.Close() //返回前关闭
		}
		logger.Error("WXChatHandler", err, c.Request.Header)
		return
	}
	client := NewClient(ws, c.Request.Header, token, auth.Id, c.ClientIP())
	logger.Info("new client ", client, c.ClientIP(), utils.FormatMac(token.M), token.Pid, c.Request.Header)
	go client.poll()
}
