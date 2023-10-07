package biz

import (
	"customer/message"
	"customer/model"
	"customer/queue"
	"encoding/json"
	"time"

	"github.com/haming123/wego/worm"
)

func clientAccountMsgCreate(m *model.ClientAccountMsg) (int64, error) {
	return worm.Model(m).Insert()
}

var watchMsgQueue = queue.NewRedisQueue("watch:msg")

func init() {
	go watchMsgQueue.Subscribe(func(bytes []byte) {
		var chatMsg *message.RecvChatMessage
		err := json.Unmarshal(bytes, &chatMsg)
		if err == nil {
			clientAccountMsgCreate(&model.ClientAccountMsg{
				MsgId:         chatMsg.Msgid,
				ClientAccount: chatMsg.Self,
				Receive:       chatMsg.From,
				Sender:        chatMsg.Sender,
				Content:       chatMsg.Message,
				MsgTime:       chatMsg.Timestamp,
				Created:       time.Now(),
			})
		}
	})
}
