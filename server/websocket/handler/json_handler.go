package handler

import (
	"customer/message"
	"encoding/json"

	"github.com/jander/golog/logger"
)

type jsonHandler[T any] struct {
	handler
	next func(int64, *T) (err error)
}

func (h *jsonHandler[T]) Handler(accountId int64, msg *message.Message) (err error) {
	if len(msg.D) == 0 {
		logger.Error("jsonHandler", "data empty")
		return
	}
	var v *T
	err = json.Unmarshal(msg.D, &v)
	if err != nil {
		logger.Error("jsonHandler->Unmarshal", string(msg.D), err)
		return
	}
	if h.next != nil {
		return h.next(accountId, v)
	}
	return
}
