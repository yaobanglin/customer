package vo

import "customer/utils"

type SalesOrderVo struct {
	ExcelRow
	CustomerAndCreateVo
	Id      string          `json:"id"`
	OrderNo string          `json:"orderNo"`
	Product string          `json:"product"`
	Price   string          `json:"price"`
	Num     int64           `json:"num"`
	Amount  string          `json:"amount"`
	Status  int16           `json:"status"`
	Created *utils.JsonTime `json:"createTime"`
}

var SalesOrderVo_Header = &[]interface{}{"id", "wxid", "name", "type", "group", "product", "price", "num", "amount", "waiter wxid", "waiter name", "time"}

func (vo *SalesOrderVo) ToExcelRow() *[]interface{} {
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
		vo.CreateId,
		vo.CreateName,
		vo.Created.String(),
	}
}
