package handler

import (
	"customer/model"
	"customer/server/biz"
	"errors"
	"fmt"
	"strings"
)

type payOrder struct {
	kefuHandle
}

func (h *payOrder) Analysis(instruct string) ([]string, error) {
	info := instruct[4:]
	info = strings.TrimSpace(info)
	arr := []string{info}
	if len(arr) < 1 {
		return nil, errors.New("")
	}
	return arr, nil
}

func (h *payOrder) Handle(data *ChatData) string {
	has, _ := biz.PaymentFindWait(data.Customer.Id)
	if has {
		return fmt.Sprintf(`[悠闲]上一笔打款申请还未处理,禁止再次提交,请联系财务...[悠闲]
[%s]`, biz.RobotOutTime())
	}
	payment := &model.Payment{
		CustomerId:      data.Customer.Id,
		CreateId:        data.Waiter.Id,
		BankInfo:        data.Args[0],
		OrderNo:         fmt.Sprintf("%d", data.Id),
		ClientAccountId: data.AccountId,
	}
	amount, _ := biz.CustomerFindAmount(data.Customer.Id)
	payment.PayAmount = amount
	_, err := biz.PaymentCreate(payment)
	if err == nil {
		return fmt.Sprintf(`[悠闲]已提交财务部处理,请耐心等待...[悠闲]
[%s]`, biz.RobotOutTime())

	}
	return ""
}

func (h *payOrder) Describe() string {
	return "/pay 支付账号"
}

func init() {
	registerHandle("/pay", &payOrder{})
}
