package handler

import (
	"customer/message"

	"github.com/jander/golog/logger"
)

type handler interface {
	Handler(msg *message.Message) ([]byte, error)
}

var gHandlers = map[int32]handler{}

func Handler(msg *message.Message) ([]byte, error) {
	h := gHandlers[msg.Type]
	if h != nil {
		return h.Handler(msg)
	}
	logger.Warn("Handler type", msg.Type)
	return nil, nil
}
