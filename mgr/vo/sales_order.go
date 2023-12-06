package vo

import (
	"customer/model"
	"customer/utils"
)

type SalesOrderVo struct {
	CustomerAndCreateVo
	Id        string          `json:"id"`
	OrderNo   string          `json:"orderNo"`
	ConfirmNo string          `json:"confirmNo"`
	Product   string          `json:"product"`
	Price     string          `json:"price"`
	Num       int64           `json:"num"`
	Amount    string          `json:"amount"`
	Status    int16           `json:"status"`
	Created   *utils.JsonTime `json:"createTime"`
}

var SalesOrderVo_Header = &[]interface{}{"id", "wxid", "name", "type", "group", "product", "price", "num", "amount", "status", "waiter wxid", "waiter name", "time"}

func (vo *SalesOrderVo) ToExcelRow() *[]interface{} {
	status := ""
	switch vo.Status {
	case model.SalesOrderCancel:
		status = "已取消"
	case model.SalesOrderSettled:
		status = "已结算"
	case model.SalesOrderNotSettled:
		status = "待结算"
	}
	return &[]interface{}{
		vo.Id,
		vo.CustomerId,
		vo.CustomerName,
		vo.CustomerTypeStr,
		vo.CustomerGroup,
		vo.Product,
		vo.Price,
		vo.Num,
		vo.Amount,
		status,
		vo.CreateId,
		vo.CreateName,
		vo.Created.String(),
	}
}
