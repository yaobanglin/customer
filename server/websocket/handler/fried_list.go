package handler

import (
	"customer/message"
	"customer/server/biz"
	"strings"

	"github.com/jander/golog/logger"
)

// type friedlistHandler struct {
// 	handler
// }

// func (h *friedlistHandler) Handler(msg *message.Message) (err error) {
// 	logger.Debug("friedlistHandler", len(msg.D))
// 	return nil
// }

func friedlistHandler(accountId int64, friends *[]friendMessage) (err error) {
	logger.Debug("friedlistHandler", len(*friends))
	for _, it := range *friends {
		logger.Debug("friedlistHandler", it.Name, it.UniqueId, it.Type)
		if strings.HasSuffix(it.UniqueId, "@chatroom") {
			biz.CustomerUpName(it.Name, it.UniqueId)
		} else if strings.HasPrefix(it.UniqueId, "wxid_") {
			biz.WaiterUpName(it.Name, it.Alias, it.UniqueId)
		}
	}
	return nil
}

func init() {
	// gHandlers[message.FriendListType] = &friedlistHandler{}
	gHandlers[message.FriendListType] = &jsonHandler[[]friendMessage]{
		next: friedlistHandler,
	}
}
