package vo

import "customer/utils"

type ClientAccountVo struct {
	Id             string         `json:"id"`
	UniqueId       string         `json:"uniqueId"`
	ClientId       int64          `json:"clientId"`
	ClientUniqueId string         `json:"clientUniqueId"`
	Name           string         `json:"name"`
	Type           int16          `json:"type"`
	Status         int16          `json:"status"`
	Created        utils.JsonTime `json:"createTime"`
	Updated        utils.JsonTime `json:"updateTime"`
}
