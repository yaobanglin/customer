package biz

import (
	"customer/cache"
	"customer/dto"
	"customer/mgr/dao"
	"customer/mgr/vo"
	"customer/model"
	"customer/utils"
	"net/http"
	"time"
)

var clientAuthDao = dao.ClientAuthDao{}

func ClientAuthList(find *dto.FindDto) (*vo.ListResponseVo[*vo.ClientVo], error) {
	total, clients, err := clientAuthDao.Find(find)
	if err != nil {
		return nil, err
	}
	records := make([]*vo.ClientVo, 0, len(clients))
	for _, it := range clients {
		records = append(records, &vo.ClientVo{
			Id:       EncodeInt64(it.Id),
			UniqueId: it.UniqueId,
			Name:     it.Name,
			Type:     it.Type,
			Status:   it.Status,
			Created:  utils.JsonTime(it.Created),
			Updated:  utils.JsonTime(it.Updated),
		})
	}
	resp := &vo.ListResponseVo[*vo.ClientVo]{
		Records:  records,
		Page:     find.Page,
		PageSize: find.PageSize,
		Total:    total,
	}
	return resp, nil
}

func ClientAuthUpdate(data *dto.ClientAuthCreateOrDto) *utils.CustomError {

	id, err := DecodeInt64(data.Id)
	if err != nil {
		return utils.NewCustomError(http.StatusBadRequest, err.Error())
	}
	m := model.ClientAuth{}
	m.Id = id
	m.Name = data.Name
	m.Type = data.Type
	m.Status = data.Status
	_, err = clientAuthDao.Update(&m)
	if err != nil {
		return utils.NewCustomError(http.StatusInternalServerError, err.Error())
	}
	cache.Del(cache.GenerateKey(model.ClientAuthTableName, id))
	return nil
}

func ClientAuthCreate(dto *dto.ClientAuthCreateOrDto) *utils.CustomError {
	m := model.ClientAuth{}
	m.Name = dto.Name
	m.Type = dto.Type
	m.Status = dto.Status
	m.UniqueId = dto.UniqueId
	m.Updated = time.Now()
	m.Created = time.Now()
	id, err := clientAuthDao.Create(&m)
	if err != nil {
		return utils.NewCustomError(http.StatusInternalServerError, err.Error())
	}
	cache.Del(cache.GenerateKey(model.ClientAuthTableName, dto.UniqueId),
		cache.GenerateKey(model.ClientAuthTableName, id))
	return nil
}
