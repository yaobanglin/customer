package handler

import (
	"customer/message"
	"encoding/json"

	"github.com/jander/golog/logger"
)

type jsonHandler[T any] struct {
	handler
	next func(*message.Message, *T) ([]byte, error)
}

func (h *jsonHandler[T]) Handler(msg *message.Message) (data []byte, err error) {
	if len(msg.D) == 0 {
		logger.Error("jsonHandler", "data empty")
		return
	}
	var v *T
	err = json.Unmarshal(msg.D, &v)
	if err != nil {
		logger.Error("jsonHandler->Unmarshal", err)
		return
	}
	if h.next != nil {
		return h.next(msg, v)
	}
	return
}
