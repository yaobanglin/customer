package vo

import "customer/utils"

type ClientVo struct {
	Id       string         `json:"id"`
	UniqueId string         `json:"uniqueId"`
	Name     string         `json:"name"`
	Type     int16          `json:"type"`
	Status   int16          `json:"status"`
	Created  utils.JsonTime `json:"createTime"`
	Updated  utils.JsonTime `json:"updateTime"`
}
