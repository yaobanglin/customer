package handler

import (
	"customer/server/biz"
	"customer/utils"
	"fmt"
)

type cancelOrder struct {
	kefuHandle
}

func (h *cancelOrder) Analysis(instruct string) ([]string, error) {
	return []string{}, nil
}

func (h *cancelOrder) Handle(data *ChatData) string {
	order, err := biz.SalesOrderCancelLast(data.Customer.Id, data.Waiter.Id)
	if err != nil {
		return fmt.Sprintf(`[悠闲]没有可取消的订单或server error[悠闲]
[%s]`, biz.RobotOutTime())
	}
	cmd := "+"
	if order.Amount < 0 {
		cmd = "-"
	}
	return fmt.Sprintf(`%s%s %d*%s=%s
Total:%s
[玫瑰]已取消[玫瑰]
ID:[%s]
[%s]`,
		cmd,
		order.Product,
		order.Num,
		utils.FormatFloat(order.Price),
		utils.FormatFloat(order.Amount),
		utils.FormatFloat(biz.SalesOrderNotSettledAmount(data.Customer.Id)),
		data.Waiter.Name,
		biz.RobotOutTime())
}

func (h *cancelOrder) Describe() string {
	return "/cancel 取消上一笔"
}

type clOrder struct {
	cancelOrder
}

func (h *clOrder) Describe() string {
	return "/cl 取消上一笔"
}
func init() {
	// registerHandle("/cancel", &cancelOrder{})
	// registerHandle("/cl", &clOrder{})
}
