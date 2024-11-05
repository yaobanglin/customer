//go:build whatsapp

package handler

import (
	"customer/message"
	"customer/utils"
	"encoding/json"

	"github.com/jander/golog/logger"
)

type forward struct {
}
type forwardResp struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    struct {
		Name  string `json:"name"`
		Query string `json:"query"`
		Self  string `json:"self"`
	} `json:"data,omitempty"`
}

type friendMessage struct {
	Name       string `json:"name"`
	Alias      string `json:"alias"`
	UniqueId   string `json:"wxid"`
	Type       int    `json:"type"`
	VerifyFlag int    `json:"verify_flag"`
}

func (h *forward) Handler(msg *message.Message) (data1 []byte, err error) {
	var data map[string]interface{}
	err1 := json.Unmarshal(msg.D, &data)
	if err1 != nil {
		logger.Error("whatsapp forward Handler", err1)
		return
	}
	data["query"] = data["wxid"]
	data["self"] = utils.EnvString("WHATSAPP_ACCOUNT", "")
	delete(data, "wxid")
	bytes, _ := json.Marshal(data)
	url := utils.EnvString("WHATSAPP_FORWARD_URL", "http://127.0.0.1/api/whatsapp/query/forward")
	bytes, err1 = whatsappRequest(url, bytes)
	if err1 != nil {
		logger.Error("whatsapp forward Handler whatsappRequest", err1)
		return
	}
	var resp *forwardResp
	err1 = json.Unmarshal(bytes, &resp)
	if err1 != nil {
		logger.Error("whatsapp forward Handler Unmarshal", err1)
		return
	}
	if resp.Status != 200 {
		logger.Error("whatsapp forward whatsappRequest", resp.Status, resp.Message)
		return
	}
	friend := friendMessage{
		Name:     resp.Data.Name,
		Alias:    resp.Data.Query,
		UniqueId: resp.Data.Query,
	}
	return message.BuilderWebSocketPacket(message.FindFriendType, friend)
}

func init() {
	forward := &forward{}
	gHandlers[message.FindFriendType] = forward
	// gHandlers[message.FriendListType] = forward
	// gHandlers[message.SelfInfoType] = forward
	// gHandlers[message.MsgClearType] = forward
	// gHandlers[message.ChatRoomMembersType] = forward

}
