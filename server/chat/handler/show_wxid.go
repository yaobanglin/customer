package handler

import (
	"customer/server/biz"
	"fmt"
)

type showWxid struct {
	ChatHandle
}

func (h *showWxid) Analysis(instruct string) ([]string, error) {
	return []string{}, nil
}

func (h *showWxid) Authority(data *ChatData) bool {
	return true
}

func (h *showWxid) Handle(data *ChatData) string {
	str := fmt.Sprintf(`您的wxid为:%s
[%s]`, data.Sender, biz.RobotOutTime())
	return str
}

func (h *showWxid) Describe() string {
	return "/showwxid 显示自己wxid"
}

func init() {
	registerHandle("/showwxid", &showWxid{})
}
