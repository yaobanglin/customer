package queue

import (
	"fmt"
	"math"
)

type EventMsg struct {
	AccountIds []int64 `json:"account_ids"`
	Data       []byte  `json:"data"`
	Type       int     `json:"type"`
}

func (msg *EventMsg) String() string {
	len := len(msg.Data)
	end := math.Min(float64(len), float64(200))
	return fmt.Sprintf("AccountIds: %v Type: %d data(%d): %v", msg.AccountIds, msg.Type, len, msg.Data[:int(end)])
}
