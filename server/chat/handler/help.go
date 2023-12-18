package handler

import (
	"customer/server/biz"
	"fmt"

	"github.com/jander/golog/logger"
)

type help struct {
	ChatHandle
}

func (h *help) Analysis(instruct string) ([]string, error) {
	return []string{}, nil
}

func (h *help) Authority(data *ChatData) bool {
	return true
}

func (h *help) Handle(data *ChatData) string {
	logger.Info("help Handle", data)
	arr := []string{}
	for _, it := range gChatHandleMaps {
		if it.Authority(data) {
			if desc := it.Describe(); len(desc) > 0 {
				arr = append(arr, it.Describe())
			}
		}
	}
	if len(arr) == 0 {
		return ""
	}
	str := "[咖啡]Help[咖啡]"
	for _, v := range arr {
		str += fmt.Sprintf(`
%s`, v)
	}
	str += fmt.Sprintf(`
[%s]`, biz.RobotOutTime())
	return str
}

func (h *help) Describe() string {
	return ""
}

func init() {
	help := &help{}
	registerHandle("/help", help)
	registerHandle("/?", help)
	registerHandle("/？", help)
}
