package vo

import (
	"customer/utils"
)

type CustomerVo struct {
	Id       string         `json:"id"`
	UniqueId string         `json:"uniqueId"`
	Name     string         `json:"name"`
	Type     int16          `json:"type"`
	TypeStr  string         `json:"typeStr"`
	Group    string         `json:"group"`
	Status   int16          `json:"status"`
	Amount   string         `json:"amount"`
	Created  utils.JsonTime `json:"createTime"`
	Updated  utils.JsonTime `json:"updateTime"`
}

var CustomerVo_Header = &[]interface{}{"id", "wxid", "name", "type", "group", "amount", "status", "last time", "create time"}

func (vo *CustomerVo) ToExcelRow() *[]interface{} {
	return &[]interface{}{
		vo.Id,
		vo.UniqueId,
		vo.Name,
		vo.TypeStr,
		vo.Group,
		vo.Amount,
		vo.Status,
		vo.Updated.String(),
		vo.Created.String(),
	}
}
