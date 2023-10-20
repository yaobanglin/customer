package biz

import (
	"customer/cache"
	"customer/dto"
	"customer/message"
	"customer/mgr/dao"
	"customer/mgr/vo"
	"customer/model"
	"customer/transfer"
	"customer/utils"
	"net/http"
	"time"
)

var clientAccountDao = dao.ClientAccountDao{}

func ClientAccountList(find *dto.FindDto) (*vo.ListResponseVo[*vo.ClientAccountVo], error) {
	total, clientAccounts, err := clientAccountDao.Find(find)
	if err != nil {
		return nil, err
	}
	records := make([]*vo.ClientAccountVo, 0, len(clientAccounts))
	clientUniqueId := ""
	for _, it := range clientAccounts {
		clientUniqueId = ""
		client := clientAuthDao.FindById(it.ClientId)
		if client != nil {
			clientUniqueId = client.UniqueId
		}
		records = append(records, &vo.ClientAccountVo{
			Id:             EncodeInt64(it.Id),
			UniqueId:       it.UniqueId,
			ClientId:       it.ClientId,
			ClientUniqueId: clientUniqueId,
			Name:           it.Name,
			Type:           it.Type,
			Status:         it.Status,
			Created:        utils.JsonTime(it.Created),
			Updated:        utils.JsonTime(it.Updated),
		})

	}
	resp := &vo.ListResponseVo[*vo.ClientAccountVo]{
		Records:  records,
		Page:     find.Page,
		PageSize: find.PageSize,
		Total:    total,
	}
	return resp, nil
}

func ClientAccountSyncInfo(strId string) *utils.CustomError {
	id, err := DecodeInt64(strId)
	if err != nil {
		return utils.NewCustomError(http.StatusBadRequest, err.Error())
	}
	transfer.PublishClientMsg(transfer.NewClientMsg([]int64{id}, message.FriendListType, nil))
	// bytes, err := message.BuilderWebSocketPacket(message.FriendListType, nil)
	// if err == nil {
	// 	gPushClientMsg([]int64{id}, bytes)
	// }
	return nil
}

func ClientAccountUpdate(data *dto.ClientAccountCreateOrDto) *utils.CustomError {
	id, err := DecodeInt64(data.Id)
	if err != nil {
		return utils.NewCustomError(http.StatusBadRequest, err.Error())
	}
	m := model.ClientAccount{}
	m.Id = id
	m.Name = data.Name
	m.Type = data.Type
	m.Status = data.Status
	m.ClientId = data.ClientId
	m.GroupId = data.GroupId
	_, err = clientAccountDao.Update(&m)
	if err != nil {
		return utils.NewCustomError(http.StatusInternalServerError, err.Error())
	}
	cache.Del(cache.GenerateKey(model.ClientAccountTableName, id))
	return nil
}

func ClientAccountCreate(dto *dto.ClientAccountCreateOrDto) *utils.CustomError {
	m := model.ClientAccount{}
	m.Name = dto.Name
	m.Type = dto.Type
	m.GroupId = dto.GroupId
	m.Status = dto.Status
	m.ClientId = dto.ClientId
	m.UniqueId = dto.UniqueId
	m.Updated = time.Now()
	m.Created = time.Now()
	id, err := clientAccountDao.Create(&m)
	if err != nil {
		return utils.NewCustomError(http.StatusInternalServerError, err.Error())
	}
	cache.Del(cache.GenerateKey(model.ClientAccountTableName, dto.UniqueId),
		cache.GenerateKey(model.ClientAccountTableName, id))
	return nil
}
