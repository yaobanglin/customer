package chat

import (
	"customer/server/biz"
	"customer/server/chat/handler"
	"strings"

	"github.com/jander/golog/logger"
)

type ChatMsg struct {
	Id        int64  `json:"id"`
	AccountId int64  `json:"account_id"`
	From      string `json:"from"`
	Sender    string `json:"sender"`
	Content   string `json:"content"`
	Self      string `json:"self"`
}

func (c *ChatMsg) Execute() string {
	var h handler.ChatHandle
	switch c.Content[0:1] {
	case "+", "-":
		h = handler.ChatHandles()[c.Content[0:1]]
	default:
		cmd := strings.ToLower(strings.Split(c.Content, " ")[0])
		h = handler.ChatHandles()[cmd]
	}
	if h == nil {
		return ""
	}
	logger.Info("handle", h, "self:", c.Self, "from:", c.From, "sender:", c.Sender, c.Content)
	args, err := h.Analysis(c.Content)
	if err != nil {
		if len(err.Error()) > 0 {
			logger.Error("Analysis", err)
		}
		return err.Error()
	}
	chatData := &handler.ChatData{
		Self:      c.Self,
		Id:        c.Id,
		AccountId: c.AccountId,
		Sender:    c.Sender,
		From:      c.From,
		Args:      args,
		Customer:  biz.CustomerFindByUniqueId(c.From),
		Waiter:    biz.WaiterFindByUniqueId(c.Sender),
	}
	logger.Debug("Authority", chatData.Customer, chatData.Waiter)
	if !h.Authority(chatData) {
		return ""
	}
	return h.Handle(chatData)
}
