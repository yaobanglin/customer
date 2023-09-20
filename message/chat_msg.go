package message

import (
	"fmt"
	"math"
)

type SendChatMessage struct {
	Message string `json:"message"`
	Type    int64  `json:"type"`
	From    string `json:"from"`
	// Self    string `json:"-"`
}
type RecvChatMessage struct {
	SendChatMessage
	IsSend    int    `json:"is_send"`
	Msgid     int64  `json:"msgid"`
	Self      string `json:"self"`
	Sender    string `json:"sender"`
	Timestamp int    `json:"timestamp"`
}

func (msg *SendChatMessage) String() string {
	len := len(msg.Message)
	end := math.Min(float64(len), float64(500))
	return fmt.Sprintf("from: %s type: %d message(%d): %s", msg.From, msg.Type, len, msg.Message[:int(end)])
}
