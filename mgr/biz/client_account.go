package biz

import (
	"customer/message"
	"customer/server/dto"
	"customer/server/vo"
	"customer/utils"
	"net/http"
)

func ClientAccountList(find *dto.FindDto) (*vo.ListResponseVo[*vo.ClientAccountVo], error) {
	return nil, nil
}

func ClientAccountSyncInfo(strId string) *utils.CustomError {
	id, err := DecodeInt64(strId)
	if err != nil {
		return utils.NewCustomError(http.StatusBadRequest, err.Error())
	}
	bytes, err := message.BuilderWebSocketPacket(message.FriendListType, nil)
	if err == nil {
		gPushClientMsg([]int64{id}, bytes)
	}
	return nil
}
