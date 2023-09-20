package handler

import "customer/model"

type ChatData struct {
	Id        int64
	AccountId int64
	Self      string
	From      string
	Sender    string
	Args      []string
	Customer  *model.Customer
	Waiter    *model.Waiter
}

var PushClientMsg func(int64, interface{})

var gChatHandles = map[string]ChatHandle{}

func ChatHandles() map[string]ChatHandle {
	return gChatHandles
}

func registerHandle(key string, h ChatHandle) {
	gChatHandles[key] = h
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
