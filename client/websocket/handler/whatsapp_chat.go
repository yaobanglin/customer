//go:build whatsapp

package handler

import (
	"bytes"
	"compress/gzip"
	"customer/message"
	"customer/utils"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/jander/golog/logger"
)

var whatsappTimeout = time.Duration(utils.EnvInt("WHATSAPP_HTTP_TIMEOUT", 30)) * time.Second
var whatsappClient = &http.Client{
	Transport: &http.Transport{
		Dial: (&net.Dialer{
			Timeout:   whatsappTimeout,
			KeepAlive: whatsappTimeout,
		}).Dial,
		TLSHandshakeTimeout:   whatsappTimeout,
		ResponseHeaderTimeout: whatsappTimeout,
		ExpectContinueTimeout: whatsappTimeout,
	},
	Timeout: whatsappTimeout,
}

func whatsappRequest(url string, body []byte) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		logger.Error("NewRequest", err)
		return nil, err
	}
	req.Header.Add("Content-Type", "application/json")
	resp, err := whatsappClient.Do(req)
	if err != nil {
		logger.Error("client.Do", err)
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("StatusCode = %d", resp.StatusCode)
	}
	defer resp.Body.Close()
	if strings.Contains(resp.Header.Get("content-encoding"), "gzip") {
		compressedReader, err1 := gzip.NewReader(resp.Body)
		if err1 != nil {
			return nil, err1
		}
		return io.ReadAll(compressedReader)
	}
	return io.ReadAll(resp.Body)
}

func chatHandler(msg *message.Message, chatMsg *message.SendChatMessage) (data []byte, err error) {
	// logger.Debug("whatsapp chatHandler", string(msg.D))
	switch chatMsg.Type {
	case message.ChatImgType, message.ChatTextType:
		var data map[string]interface{}
		err = json.Unmarshal(msg.D, &data)
		if err != nil {
			// logger.Error("whatsapp chatHandler", err)
			return nil, err
		}
		data["self"] = utils.EnvString("WHATSAPP_ACCOUNT", "")
		bytes, _ := json.Marshal(data)
		url := utils.EnvString("WHATSAPP_SENDMSG_URL", "http://127.0.0.1/api/whatsapp/send/msg")
		bytes, err = whatsappRequest(url, bytes)
		if err != nil {
			// logger.Error("whatsapp chatHandler whatsappRequest", err)
			return nil, err
		}
	}
	return nil, nil
}

func init() {
	gHandlers[message.ChatType] = &jsonHandler[message.SendChatMessage]{
		next: chatHandler,
	}
}
