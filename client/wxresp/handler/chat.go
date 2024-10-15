package handler

import (
	"customer/client/conf"
	"customer/client/transfer"
	"customer/message"
	"regexp"
	"strings"
)

func chatHandler(_type int, data *message.RecvChatMessage) {
	if !strings.HasSuffix(data.From, "@chatroom") {
		return
	}
	if data.Type == message.ChatTextType {
		data.Message = strings.TrimSpace(data.Message)
		// prefixs := []string{"+", "-", "/"}
		// for _, prefix := range prefixs {
		// 	if strings.HasPrefix(data.Message, prefix) {
		// 		// logger.Debug("chatHandler", data.From, data.Sender, data.Type, data.Message)
		// 		transfer.SendWebSocket(message.ChatType, data)
		// 		return
		// 	}
		// }
		for _, it := range conf.Conf().Chat.Msg.Regexps {
			reg := regexp.MustCompile(it)
			if len(reg.FindAllStringSubmatch(data.Message, -1)) > 0 {
				transfer.SendWebSocket(message.ChatType, data)
			}
		}
	} else if data.Type == message.ChatSystemType {
		// logger.Debug("chatHandler", data.From, data.Sender, data.Type, data.Message)
		transfer.SendWebSocket(message.ChatType, data)
	}
}

func init() {
	gHandlers[message.ChatType] = &jsonHandler[message.RecvChatMessage]{next: chatHandler}
}
