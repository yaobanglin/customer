package handler

import (
	"customer/client/conf"
	"customer/message"

	"github.com/jander/golog/logger"
)

func init() {
	gHandlers[message.ConfigType] = &jsonHandler[message.ClientConfig]{
		next: func(m *message.Message, confg *message.ClientConfig) (data []byte, err error) {
			conf.Conf().Chat.Msg.Regexps = confg.ChatMsgRegexps
			logger.Info("ChatMsgRegexps", confg.ChatMsgRegexps)
			return nil, nil
		},
	}
}
