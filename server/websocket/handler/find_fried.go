package handler

import (
	"customer/message"
	"customer/server/biz"
	"strings"
)

type friendMessage struct {
	Name       string `json:"name"`
	Alias      string `json:"alias"`
	UniqueId   string `json:"wxid"`
	Type       int    `json:"type"`
	VerifyFlag int    `json:"verify_flag"`
}

func friendHandler(accountId int64, msg *friendMessage) (err error) {
	msg.Name = strings.TrimSpace(msg.Name)
	if len(msg.Name) == 0 {
		return
	}
	if strings.HasSuffix(msg.UniqueId, "@chatroom") || strings.HasSuffix(msg.UniqueId, "@g.us") {
		biz.CustomerUpName(msg.Name, msg.UniqueId)
	} else {
		biz.WaiterUpName(msg.Name, msg.Alias, msg.UniqueId)
	}
	return
}

func init() {
	gHandlers[message.FindFriendType] = &jsonHandler[friendMessage]{
		next: friendHandler,
	}
}
