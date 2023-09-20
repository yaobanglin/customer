package handler

import (
	"customer/client/transfer"
	"customer/message"
)

type forward struct {
}

func (h *forward) Handler(_type int, data []byte) {
	transfer.SendWebSocket(int32(_type), data)
}

var gForward = &forward{}

func init() {
	gHandlers[message.FindFriendType] = gForward
	gHandlers[message.FriendListType] = gForward
	gHandlers[message.SelfInfoType] = gForward
	gHandlers[message.MsgClearType] = gForward
	gHandlers[message.ChatRoomMembersType] = gForward
}
