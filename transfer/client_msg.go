package transfer

import (
	"customer/message"
	"fmt"
	"math"
	"time"

	"github.com/jander/golog/logger"
)

type ClientMsg struct {
	AccountIds []int64 `json:"account_ids"`
	Data       []byte  `json:"data"`
	Type       int     `json:"type"`
	Time       int64   `json:"time"`
}

func (msg *ClientMsg) String() string {
	len := len(msg.Data)
	end := math.Min(float64(len), float64(200))
	return fmt.Sprintf("AccountIds: %v Time: %d Type: %d data(%d): %v", msg.AccountIds, msg.Time, msg.Type, len, msg.Data[:int(end)])
}

func NewClientMsg(accountIds []int64, _type int32, data interface{}) *ClientMsg {
	if len(accountIds) == 0 {
		logger.Warn("NewEventMsg", accountIds, _type, data)
		return nil
	}
	msg := &ClientMsg{
		AccountIds: accountIds,
		Time:       time.Now().Unix(),
	}
	msg.Data, _ = message.BuilderWebSocketPacket(_type, data)
	return msg
}
