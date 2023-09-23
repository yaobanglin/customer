package handler

import (
	"customer/model"
	"customer/server/biz"
	"customer/utils"
	"fmt"
)

type show struct {
	ChatHandle
}

func (h *show) Analysis(instruct string) ([]string, error) {
	return []string{}, nil
}

func (h *show) Handle(data *ChatData) string {
	arrs, err := biz.SalesOrderStatNotSettled(data.Customer.Id)
	if err != nil {
		return ""
	}
	amount, _ := biz.CustomerFindAmount(data.Customer.Id)
	str := fmt.Sprintf("[咖啡]Prepayments: %s[咖啡]", utils.FormatFloat(amount))
	for _, v := range arrs {
		// if v.Num > 0 {
		str += fmt.Sprintf(`
%s %d*%s=%s`, v.Product, v.Num, utils.FormatFloat(v.Price), utils.FormatFloat(v.Amount))
		// }
	}
	amount = biz.SalesOrderNotSettledAmount(data.Customer.Id)
	str += fmt.Sprintf(`
	
total:%s
[%s]`, utils.FormatFloat(amount), biz.RobotOutTime())
	return str
}

func (h *show) Authority(data *ChatData) bool {
	if data.Customer == nil || data.Customer.Status == model.CustomerStatusOff {
		return false
	}
	return true
}

func (h *show) Describe() string {
	return "/show"
}

func init() {
	registerHandle("/show", &show{})
}
