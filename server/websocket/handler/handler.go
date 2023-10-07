package handler

import (
	"customer/message"
	"customer/utils"

	"github.com/jander/golog/logger"
)

type handler interface {
	Handler(int64, *message.Message) (err error)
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
