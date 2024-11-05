package handler

import (
	"customer/cache"
	"customer/message"
	"customer/model"
	"customer/queue"
	"customer/server/biz"
	"customer/server/chat"
	"customer/server/dao"
	"customer/transfer"
	"customer/utils"
	"strings"

	"github.com/jander/golog/logger"
)

var watchMsgQueue = queue.NewRedisQueue("watch:msg")

func ChatInstruct(accountId int64, msg *message.RecvChatMessage) (err error) {

	// if biz.ClientAccountFindById(accountId).Type != model.ClientAccountTypeMain { //非主机器人不处理指令
	// 	return nil
	// }

	if utils.EnvBool("ENABLE_WATCH_MSG", false) {
		watchMsgQueue.Publish(msg)
	}

	instruct := chat.ChatMsg{
		Id:        msg.Msgid,
		Sender:    msg.Sender,
		From:      msg.From,
		Content:   msg.Message,
		Self:      msg.Self,
		AccountId: accountId,
	}

	chatMsg := instruct.Execute()
	if len(chatMsg) == 0 {
		return
	}
	if utils.EnvBool("SILENCE_MODE", false) {
		logger.Debug("SILENCE_MODE", chatMsg)
		return
	}
	sendMsg := &message.SendChatMessage{
		From:    msg.From,
		Type:    message.ChatTextType,
		Message: chatMsg,
	}
	ids := []int64{accountId}
	customer := biz.CustomerFindByUniqueId(msg.From)
	if customer != nil {
		ids, _ = biz.CustomerFindAccountIdsByCustomerId(customer.Id)
	}
	transfer.PublishClientMsg(transfer.NewClientMsg(ids, message.ChatType, sendMsg))
	return nil
}
func chatSystemMsg(msg *message.RecvChatMessage) (err error) {
	customer := biz.CustomerFindByUniqueId(msg.From)
	if customer == nil || customer.Status == model.CustomerStatusOff {
		return
	}
	if strings.Contains(msg.Message, "修改群名为") {
		arr := strings.Split(msg.Message, `“`)
		if len(arr) >= 2 {
			arr = strings.Split(arr[1], `”`)
			if len(arr) >= 1 {
				biz.CustomerUpName(arr[0], msg.From)
			}
		}
	} else if strings.Contains(msg.Message, "已解散该群聊") {
		biz.CustomerUpStatus(model.CustomerStatusOff, customer.Id)
	}
	return nil
}
func chatHandler(accountId int64, msg *message.RecvChatMessage) (err error) {
	// logger.Debug("chatHandler", *msg)
	if !strings.HasSuffix(msg.From, "@chatroom") && !strings.HasSuffix(msg.From, "@g.us") {
		return
	}
	key := cache.GenerateKey("chat", "msgs", msg.Msgid)
	dao.GetKeyLock().Lock(key)
	defer dao.GetKeyLock().Unlock(key)
	if cache.GetInt(key, 0) != 0 { //已处理过的消息不在处理
		return
	}
	cache.Set(key, 1, 60*60*24*2)
	switch msg.Type {
	case message.ChatTextType:
		return ChatInstruct(accountId, msg)
	case message.ChatSystemType:
		return chatSystemMsg(msg)
	default:
		logger.Warn("chatHandler", *msg)
	}
	return
}

func init() {
	gHandlers[message.ChatType] = &jsonHandler[message.RecvChatMessage]{
		next: chatHandler,
	}
}
