//go:build wxchat

package handler

import (
	"customer/client/bridge"
	"customer/client/conf"
	"customer/message"
	"customer/utils"
	"encoding/base64"
	"fmt"
	"math/rand"
	"os"
	"time"
)

func chatHandler(msg *message.Message, chatMsg *message.SendChatMessage) (err error) {
	switch chatMsg.Type {
	case message.ChatTextType:
		bridge.Reqeust(int(msg.Type), msg.D)
	case message.ChatImgType:
		return chatImgHandler(msg, chatMsg)
		// bridge.Reqeust(int(msg.Type), msg.D)
	}
	return
}

func uuidString() string {
	b := make([]byte, 16)
	for i := 0; i < 16; i++ {
		b[i] = byte(rand.Intn(0xFF))
	}
	// rand.Read(b)
	return fmt.Sprintf("%x%x%x%x%x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func chatImgHandler(msg *message.Message, chatMsg *message.SendChatMessage) (err error) {
	buffer, err := base64.StdEncoding.DecodeString(chatMsg.Message)
	if err != nil {
		return
	}
	path := fmt.Sprintf("%sresource%c%s%c%s.png", conf.Conf().Path, os.PathSeparator, time.Now().Format("2006-01"), os.PathSeparator, uuidString())
	utils.EnsureDirExist(path)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.Write(buffer)
	if err != nil {
		return err
	}
	chatMsg.Message = path
	file.Close()
	bridge.Reqeust(int(msg.Type), chatMsg)
	return nil
}

func init() {
	gHandlers[message.ChatType] = &jsonHandler[message.SendChatMessage]{
		next: chatHandler,
	}
}
