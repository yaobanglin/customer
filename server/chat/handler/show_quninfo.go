package handler

import (
	"customer/model"
	"customer/server/biz"
	"customer/utils"
	"fmt"
)

type showGroupInfo struct {
	ChatHandle
}

func (h *showGroupInfo) Analysis(instruct string) ([]string, error) {
	return []string{}, nil
}

func (h *showGroupInfo) Handle(data *ChatData) string {
	amount, _ := biz.CustomerFindAmount(data.Customer.Id)
	str := fmt.Sprintf("[咖啡]Prepayments: %s[咖啡]", utils.FormatFloat(amount))
	str += fmt.Sprintf(`
wxid: %s
name: %s
type: %d
group: %s
[%s]`, data.Customer.UniqueId, data.Customer.Name, data.Customer.Type, data.Customer.Group, biz.RobotOutTime())
	return str
}

func (h *showGroupInfo) Authority(data *ChatData) bool {
	if data.Customer == nil || data.Customer.Status == model.CustomerStatusOff {
		return false
	}
	return true
}

func (h *showGroupInfo) Describe() string {
	return "/showquninfo 显示群信息"
}

func init() {
	registerHandle("/showquninfo", &showGroupInfo{})
}
