package transfer

import (
	"customer/queue"
	"encoding/json"

	"github.com/jander/golog/logger"
)

var clientMsgQueue = queue.NewRedisQueue("push:client:msg")

func PublishClientMsg(msg *ClientMsg) {
	logger.Debug("PublishClientMsg", msg)
	if msg == nil || len(msg.AccountIds) == 0 || msg.Data == nil {
		return
	}
	clientMsgQueue.Publish(msg)
}

func SubscribeClientMsg(f func(*ClientMsg)) {
	clientMsgQueue.Subscribe(func(data []byte) {
		var clientMsg *ClientMsg
		err := json.Unmarshal(data, &clientMsg)
		if err != nil {
			logger.Error("SubscribeClientMsg->Unmarshal", err)
		}
		if f != nil {
			f(clientMsg)
		}
	})
}
