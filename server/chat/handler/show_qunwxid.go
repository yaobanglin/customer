package handler

import (
	"customer/server/biz"
	"fmt"
)

type showGroupWxid struct {
	ChatHandle
}

func (h *showGroupWxid) Analysis(instruct string) ([]string, error) {
	return []string{}, nil
}

func (h *showGroupWxid) Authority(data *ChatData) bool {
	return true
}

func (h *showGroupWxid) Handle(data *ChatData) string {
	str := fmt.Sprintf(`些群wxid为:%s
[%s]`, data.From, biz.RobotOutTime())
	return str
}

func (h *showGroupWxid) Describe() string {
	return "/showqunwxid 显示群wxid"
}

func init() {
	registerHandle("/showqunwxid", &showGroupWxid{})
}
