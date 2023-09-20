package vo

import "customer/utils"

type PaymentVo struct {
	CustomerAndCreateVo
	Id           string         `json:"id"`
	OrderNo      string         `json:"orderNo"`
	BankInfo     string         `json:"bankInfo"`
	PayAmount    string         `json:"payAmount"`
	BeforeAmount string         `json:"beforeAmount,omitempty"`
	FinanceName  string         `json:"financeName,omitempty"`
	Voucher      string         `json:"voucher,omitempty"`
	Note         string         `json:"note,omitempty"`
	Status       int16          `json:"status"`
	Created      utils.JsonTime `json:"createTime"`
	Updated      utils.JsonTime `json:"updateTime"`
}

var PaymentVo_Header = &[]interface{}{"id", "wxid", "name", "type", "group", "pay amount", "before amount", "pay time", "finance name", "note"}

func (vo *PaymentVo) ToExcelRow() *[]interface{} {
	return &[]interface{}{
		vo.Id,
		vo.CustomerId,
		vo.CustomerName,
		vo.CustomerTypeStr,
		vo.CustomerGroup,
		vo.PayAmount,
		vo.BeforeAmount,
		vo.Updated.String(),
		vo.FinanceName,
		vo.Note,
	}
}
