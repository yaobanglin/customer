package handler

import (
	"customer/model"
	"customer/server/biz"
	"customer/utils"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/jander/golog/logger"
	"github.com/shopspring/decimal"
)

type confirmOrder struct {
	kefuHandle
	biz  biz.ConfirmOrderBiz
	base int64
}

func (h *confirmOrder) Analysis(instruct string) ([]string, error) {
	instruct = strings.TrimSpace(instruct)
	if strings.Index(instruct, "⏰") != -1 {
		return nil, errors.New("")
	}
	reg := regexp.MustCompile(`^(\+|\-)([\S]*)\s+([\d]*)\*([0-9]+\.[0-9]{1,5}|[0-9]+\.*[0-9]*)#([0-9a-zA-Z]{6}|000)`)
	instruct = strings.TrimSpace(instruct)
	result := reg.FindAllStringSubmatch(instruct, -1)
	if len(result) == 0 || len(result[0]) < 5 {
		return nil, errors.New("")
	}
	return result[0][1:], nil
}

func (h *confirmOrder) parse(data *ChatData) (*biz.ConfirmOrder, error) {
	product := data.Args[1]
	num, err := strconv.ParseInt(data.Args[2], 10, 32)
	if err != nil {
		return nil, errors.New(fmt.Sprintf(`[骷髅]数量:'%s'格式错误,请使+xx 50*4.5#xxxxxx这种格式[骷髅]
[%s]`, data.Args[2], biz.RobotOutTime()))
	}
	price, err := strconv.ParseFloat(data.Args[3], 64)
	if err != nil {
		return nil, errors.New(fmt.Sprintf(`[骷髅]单价:'%s'格式错误,请使+xx 50*4.5#xxxxxx这种格式[骷髅]
[%s]`, data.Args[3], biz.RobotOutTime()))
	}
	if price <= 0 || price > 10.0 {
		return nil, errors.New(fmt.Sprintf(`[骷髅]单价:'%s'错误应大于0且不大于10,请使+xx 50*4.5#xxxxxx这种格式[骷髅]
[%s]`, data.Args[3], biz.RobotOutTime()))
	}
	no := data.Args[4]
	num *= h.base
	return &biz.ConfirmOrder{
		Id:               data.Id,
		No:               no,
		Product:          product,
		Num:              num,
		Price:            price,
		CustomerUniqueId: data.Customer.UniqueId,
		CustomerName:     data.Customer.Name,
	}, nil
}

func (h *confirmOrder) noConfirmOrder(data *ChatData, confirmOrder *biz.ConfirmOrder) string {
	salesOrder := &model.SalesOrder{
		CustomerId:      data.Customer.Id,
		CreateId:        data.Waiter.Id,
		OrderNo:         fmt.Sprintf("%d", data.Id),
		ConfirmNo:       confirmOrder.No,
		ClientAccountId: data.AccountId,
		Product:         confirmOrder.Product,
		Num:             confirmOrder.Num,
		Price:           confirmOrder.Price,
	}
	amount := decimal.NewFromFloat(salesOrder.Price).Mul(decimal.NewFromFloat(float64(salesOrder.Num)))
	salesOrder.Amount, _ = amount.Float64()
	_, err := biz.SalesOrderCreate(salesOrder)
	if err != nil {
		logger.Error(*data, err)
		return ""
	}
	balanceAmount, _ := biz.CustomerFindAmount(data.Customer.Id)
	return fmt.Sprintf(`%s%s %d*%s=%s
Total:%s
[玫瑰]已记帐[玫瑰]
[咖啡]Prepayments:%s[咖啡]
ID:[%s]
[%s]`,
		data.Args[0],
		salesOrder.Product,
		int64(math.Abs(float64(salesOrder.Num))),
		utils.FormatFloat(salesOrder.Price),
		utils.FormatFloat(salesOrder.Amount),
		utils.FormatFloat(biz.SalesOrderNotSettledAmount(data.Customer.Id)),
		utils.FormatFloat(balanceAmount),
		data.Waiter.Name,
		biz.RobotOutTime())
}

func (h *confirmOrder) checkSalesCard(data *ChatData, confirmOrderNo string) error {
	if !utils.EnvBool("SALES_CARD_CHECK", false) {
		return nil
	}
	salesCards, _ := biz.GetSalesCardByOrderNo(data.Customer.Id, confirmOrderNo)
	if len(salesCards) == 0 {
		return errors.New(fmt.Sprintf(`当前群内未发此卡
请检查%s流水号是否加错群`, confirmOrderNo))
	}
	if utils.EnvBool("SALES_CARD_CHECK_WAITER", true) {
		for _, salesCard := range salesCards {
			if salesCard.CreateId == data.Waiter.Id {
				return nil
			}
		}
		return errors.New(fmt.Sprintf(`请检查%s流水号是否为你发的卡
ID:[%s]`, confirmOrderNo, data.Waiter.Name))
	}

	return nil
}

func (h *confirmOrder) errors(confirmOrder *biz.ConfirmOrder, err string) string {
	return fmt.Sprintf(`[骷髅]记账失败[骷髅]
%s
[%s]`, err, biz.RobotOutTime())
}

func (h *confirmOrder) checkDuplicate(data *ChatData, order *biz.ConfirmOrder) error {
	if utils.EnvBool("SALES_ORDER_CHECK_CONFIRMNO", true) {
		salesOrders, _ := biz.GetSalesOrderByConfirmNo(data.Customer.Id, order.No, order.Num, order.Price)
		if len(salesOrders) > 0 {
			return errors.New(fmt.Sprintf(`%s流水号已记账，请检查是否重复使用或改用000
ID:[%s]`, order.No, data.Waiter.Name))
		}
	}
	return nil
}
func (h *confirmOrder) Handle(data *ChatData) string {
	confirmOrder, err := h.parse(data)
	if err != nil {
		return err.Error()
	}

	if strings.EqualFold(confirmOrder.No, "000") {
		return h.noConfirmOrder(data, confirmOrder)
	}

	err = h.checkSalesCard(data, confirmOrder.No)
	if err != nil {
		return h.errors(confirmOrder, err.Error())
	}
	err = h.checkDuplicate(data, confirmOrder)
	if err != nil {
		return h.errors(confirmOrder, err.Error())
	}
	ok, err := h.biz.Do(confirmOrder)
	if err != nil {
		logger.Error(*data, err)
		return h.errors(confirmOrder, err.Error())
	}

	if ok {
		return h.noConfirmOrder(data, confirmOrder)
	}
	return ""
}

func (h *confirmOrder) Describe() string {
	return "+xx 100*6.1#xxxxxx"
}

func init() {
	if utils.EnvInt("ORDER_HANDLE_TYPE", 1) == 1 {
		confirmOrderBiz := biz.NewConfirmOrderBiz()
		add := &confirmOrder{
			biz:  confirmOrderBiz,
			base: 1,
		}
		sub := &confirmOrder{
			biz:  confirmOrderBiz,
			base: -1,
		}
		registerHandle("+", add)
		registerHandle("-", sub)
	}
}
