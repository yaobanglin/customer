package handler

import (
	"customer/model"
	"strings"
)

type ChatData struct {
	Id        uint64
	AccountId int64
	Self      string
	From      string
	Sender    string
	Args      []string
	Customer  *model.Customer
	Waiter    *model.Waiter
}

var gChatHandleMaps = map[string]ChatHandle{}
var gChatHandles = []ChatHandle{}

func registerHandle(key string, h ChatHandle) {
	gChatHandleMaps[key] = h
}

func FindChatHandle(text string) ChatHandle {
	switch text[0:1] {
	case "+", "-":
		return gChatHandleMaps[text[0:1]]
	default:
		cmd := strings.ToLower(strings.Split(text, " ")[0])
		h := gChatHandleMaps[cmd]
		if h != nil {
			return h
		}
	}
	for _, v := range gChatHandles {
		_, err := v.Analysis(text)
		if err == nil {
			return v
		}
	}
	return nil
}

func registerHandles(h ChatHandle) {
	gChatHandles = append(gChatHandles, h)
}

type ChatHandle interface {
	Authority(data *ChatData) bool
	Analysis(instruct string) ([]string, error)
	Handle(data *ChatData) string
	Describe() string
}

type kefuHandle struct {
	ChatHandle
}

func (h *kefuHandle) Authority(data *ChatData) bool {
	if data.Customer == nil || data.Customer.Status == model.CustomerStatusOff {
		return false
	}
	if data.Waiter == nil || data.Waiter.Status == model.WaiterStatusOff {
		return false
	}
	return true
}
