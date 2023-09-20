package handler

import (
	"encoding/json"

	"github.com/jander/golog/logger"
)

type handler interface {
	Handler(_type int, data []byte)
}

var gHandlers = map[int]handler{}

func Handlers() map[int]handler {
	return gHandlers
}

func ForwardHandler(_type int, data []byte) {
	gForward.Handler(_type, data)
}

type jsonHandler[T any] struct {
	handler
	next func(_type int, data *T)
}

func (h *jsonHandler[T]) Handler(_type int, data []byte) {
	if len(data) == 0 {
		logger.Error("jsonHandle", "data empty")
		return
	}
	var v *T
	err := json.Unmarshal(data, &v)
	if err != nil {
		logger.Error("jsonHandle->Unmarshal", err)
		return
	}
	if h.next != nil {
		h.next(_type, v)
	}
}
