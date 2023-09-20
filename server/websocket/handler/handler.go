package handler

import (
	"customer/message"
	"customer/server/chat"
	"customer/utils"

	"github.com/jander/golog/logger"
)

var pushClientMsg func(int64, interface{})

type handler interface {
	Handler(int64, *message.Message) (err error)
}

func SetPushClientMsg(f func(int64, interface{})) {
	pushClientMsg = f
	chat.SetPushClientMsg(f)
}

var gHandlers = map[int32]handler{}

func Handler(accountId int64, msg *message.Message) (err error) {
	defer utils.RecoverListen("ws Handler")
	h := gHandlers[msg.Type]
	if h != nil {
		return h.Handler(accountId, msg)
	}
	logger.Warn("Handler type", msg.Type, string(msg.D))
	return
}
