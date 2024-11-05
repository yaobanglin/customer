//go:build whatsapp

package main

import (
	"customer/client/transfer"
	"customer/message"
	"customer/utils"
	"hash/crc64"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jander/golog/logger"
)

type resp struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func newResp(status int, msg string, data interface{}) *resp {
	return &resp{
		Status:  status,
		Message: msg,
		Data:    data,
	}
}

func newRespOk(data interface{}) *resp {
	return &resp{
		Status:  http.StatusOK,
		Message: "OK",
		Data:    data,
	}
}

func respError(c *gin.Context, status int, msg string) {
	c.JSON(status, newResp(status, msg, nil))
}

func respOk(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, newRespOk(data))
}

type RecvChatMessage struct {
	Message   string `json:"message"`
	Type      int64  `json:"type"`
	From      string `json:"from"`
	IsSend    int    `json:"is_send"`
	Msgid     string `json:"msgid"`
	Self      string `json:"self"`
	Sender    string `json:"sender"`
	Timestamp int    `json:"timestamp"`
}

func HttpInit(group *gin.RouterGroup) {
	group.POST("api/whatsapp/push/msg", func(ctx *gin.Context) {
		var request *RecvChatMessage
		err := ctx.ShouldBind(&request)
		if err != nil {
			respError(ctx, 500, err.Error())
			return
		}
		msg := message.RecvChatMessage{
			SendChatMessage: message.SendChatMessage{
				Message: request.Message,
				Type:    request.Type,
				From:    request.From,
			},
			IsSend:    request.IsSend,
			Msgid:     crc64.Checksum([]byte(request.Msgid), crc64.MakeTable(crc64.ECMA)),
			Sender:    request.Sender,
			Timestamp: request.Timestamp,
			Self:      request.Self,
		}
		logger.Debug("api/whatsapp/push/msg", msg.String())
		account := utils.EnvString("WHATSAPP_ACCOUNT", "")
		if !strings.Contains(request.Self, account) {
			respError(ctx, 400, "self error")
			return
		}
		transfer.SendWebSocket(message.ChatType, msg)
		respOk(ctx, nil)
	})

	group.POST("api/whatsapp/send/msg", func(ctx *gin.Context) {
		bytes, err := ctx.GetRawData()
		logger.Debug("api/whatsapp/send/msg", string(bytes), err)
		respOk(ctx, nil)
	})

	group.POST("api/whatsapp/query/forward", func(ctx *gin.Context) {
		bytes, err := ctx.GetRawData()
		logger.Debug("api/whatsapp/query/forward", string(bytes), err)
		respOk(ctx, map[string]interface{}{
			"query": "34586886972@g.us",
			"self":  "8613777599882@c.us",
			"name":  "whatsapp机器人🤖️🤖️",
		})
	})
}
