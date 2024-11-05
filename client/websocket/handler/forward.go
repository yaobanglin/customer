//go:build wxchat

package handler

import (
	"customer/client/bridge"
	"customer/message"
)

type forward struct {
}

func (h *forward) Handler(msg *message.Message) (data []byte, err error) {
	bridge.Reqeust(int(msg.Type), msg.D)
	return nil
}

func init() {
	forward := &forward{}
	gHandlers[message.FindFriendType] = forward
	gHandlers[message.FriendListType] = forward
	gHandlers[message.SelfInfoType] = forward
	gHandlers[message.MsgClearType] = forward
	gHandlers[message.ChatRoomMembersType] = forward

}
