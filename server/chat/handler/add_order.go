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

type addOrder struct {
	kefuHandle
	instructErr error
}

type subOrder struct {
	addOrder
}

func (h *addOrder) Analysis(instruct string) ([]string, error) {
	instruct = strings.TrimSpace(instruct)
	if strings.Index(instruct, "⏰") != -1 {
		return nil, errors.New("")
	}
	// reg := regexp.MustCompile(`^(\+|\-)([\S]*)\s*([\d]*)\*([0-9]\.[0-9]{1,4}|[1-9]|10|10.0{1,4})$`)
	reg := regexp.MustCompile(`^(\+|\-)([\S]*)\s+([\d]*)\*([0-9]+\.[0-9]{1,5}|[0-9]+\.*[0-9]*)`)
	instruct = strings.TrimSpace(instruct)
	result := reg.FindAllStringSubmatch(instruct, -1)
	if len(result) == 0 || len(result[0]) < 5 {
		return nil, errors.New("")
	}
	// 	strPrice := result[0][4]
	// 	price, err := strconv.ParseFloat(strPrice, 10)
	// 	if err != nil {
	// 		return nil, errors.New(fmt.Sprintf(`[骷髅]单价:'%s'格式错误,请使%sxx 50*4.5这种格式[骷髅]
	// [%s]`, strPrice, result[0][0][:1], biz.RobotOutTime()))
	// 	}
	// 	if price <= 0 || price > 10.0 {
	// 		return nil, errors.New(fmt.Sprintf(`[骷髅]单价:'%s'错误应大于0且不大于10,请使%sxx 50*4.5这种格式[骷髅]
	// [%s]`, strPrice, result[0][0][:1], biz.RobotOutTime()))
	// 	}
	return result[0], nil
}

func (h *addOrder) Handle(data *ChatData) string {
	salesOrder := &model.SalesOrder{
		CustomerId:      data.Customer.Id,
		CreateId:        data.Waiter.Id,
		OrderNo:         fmt.Sprintf("%d", data.Id),
		ClientAccountId: data.AccountId,
	}
	salesOrder.Product = data.Args[2]
	strNum := data.Args[3]
	if len(strNum) == 0 {
		salesOrder.Product = ""
		strNum = data.Args[2]
	}
	var err error
	salesOrder.Num, err = strconv.ParseInt(strNum, 10, 32)
	if err != nil {
		return fmt.Sprintf(`[骷髅]数量:'%s'格式错误,请使%sxx 50*4.5这种格式[骷髅]
[%s]`, strNum, data.Args[0][:1], biz.RobotOutTime())
	}
	if strings.HasPrefix(data.Args[0], "-") {
		salesOrder.Num = -salesOrder.Num
	}
	salesOrder.Price, err = strconv.ParseFloat(data.Args[4], 64)
	if err != nil {
		return fmt.Sprintf(`[骷髅]单价:'%s'格式错误,请使%sxx 50*4.5这种格式[骷髅]
[%s]`, data.Args[4], data.Args[0][:1], biz.RobotOutTime())
	}
	if salesOrder.Price <= 0 || salesOrder.Price > 10.0 {
		return fmt.Sprintf(`[骷髅]单价:'%s'错误应大于0且不大于10,请使%sxx 50*4.5这种格式[骷髅]
[%s]`, data.Args[4], data.Args[0][:1], biz.RobotOutTime())
	}

	amount := decimal.NewFromFloat(salesOrder.Price).Mul(decimal.NewFromFloat(float64(salesOrder.Num)))
	salesOrder.Amount, _ = amount.Float64()
	_, err = biz.SalesOrderCreate(salesOrder)
	if err != nil {
		logger.Error(*data, err)
		return ""
	}
	return fmt.Sprintf(`%s%s %d*%s=%s
Total:%s
[玫瑰]已记帐[玫瑰]
ID:[%s]
[%s]`,
		data.Args[0][0:1],
		salesOrder.Product,
		int64(math.Abs(float64(salesOrder.Num))),
		utils.FormatFloat(salesOrder.Price),
		utils.FormatFloat(salesOrder.Amount),
		utils.FormatFloat(biz.SalesOrderNotSettledAmount(data.Customer.Id)),
		// data.Sender,
		data.Waiter.Name,
		biz.RobotOutTime())
}

func (h *addOrder) Describe() string {
	return "+Axx 100*6.1"
}

func (h *subOrder) Describe() string {
	return "-Axx 100*6.1"
}

func init() {
	instructErr := errors.New("instruct error")
	registerHandle("+", &addOrder{instructErr: instructErr})
	registerHandle("-", &subOrder{
		addOrder: addOrder{
			instructErr: instructErr,
		},
	})
}
