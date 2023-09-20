package handler

import (
	"customer/server/biz"
)

type settled struct {
	kefuHandle
}

func (h *settled) Analysis(instruct string) ([]string, error) {
	return []string{}, nil
}

func (h *settled) Handle(data *ChatData) string {
	biz.SalesOrderSettlement(data.Customer.Id)
	return biz.SalesOrderSettlementMsg(data.Customer.Id)
}

func (h *settled) Describe() string {
	return "/js"
}

func init() {
	registerHandle("/js", &settled{})
}
