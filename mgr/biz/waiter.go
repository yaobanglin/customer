package biz

import (
	"customer/cache"
	"customer/model"
	"customer/server/dao"
	"customer/server/dto"
	"customer/server/vo"
	"customer/utils"
)

func waiterToWaiterVo(m *model.Waiter) *vo.WaiterVo {
	return &vo.WaiterVo{
		Id:       EncodeInt64(m.Id),
		Name:     m.Name,
		UniqueId: m.UniqueId,
		Type:     m.Type,
		Status:   m.Status,
		Created:  utils.JsonTime(m.Created),
		Updated:  utils.JsonTime(m.Updated),
	}
}

func WaiterList(find *dto.FindDto) (*vo.ListResponseVo[*vo.WaiterVo], error) {
	total, Waiters, err := dao.GetWaiterDao().Find(find)
	if err != nil {
		return nil, err
	}
	records := []*vo.WaiterVo{}
	for _, it := range Waiters {
		records = append(records, waiterToWaiterVo(&it))
	}
	resp := &vo.ListResponseVo[*vo.WaiterVo]{
		Records:  records,
		Page:     find.Page,
		PageSize: find.PageSize,
		Total:    total,
	}
	return resp, nil
}

func WaiterCreate(waiter *dto.WaiterCreateOrUpDto) error {
	id, err := dao.GetWaiterDao().Create(&model.Waiter{
		UniqueId: waiter.UniqueId,
		Name:     waiter.Name,
		Status:   waiter.Status,
		Type:     0,
	})
	if err == nil {
		cache.Del(cache.GenerateKey(model.WaiterTableName, waiter.UniqueId),
			cache.GenerateKey(model.WaiterTableName, id))
	}
	return err
}

func WaiterUpdate(waiter *dto.WaiterCreateOrUpDto) error {
	// var err error
	id, err := DecodeInt64(waiter.Id)
	if err != nil {
		return err
	}
	_, err = dao.GetWaiterDao().Update(&model.Waiter{
		Id:       id,
		UniqueId: waiter.UniqueId,
		Name:     waiter.Name,
		Status:   waiter.Status,
	})
	if err == nil {
		// gCustomersCache.Remove(id)
		cache.Del(cache.GenerateKey(model.WaiterTableName, id))
	}
	return err
}

func WaiterDelete(hashId string) error {
	var err error
	id, err := DecodeInt64(hashId)
	if err != nil {
		return err
	}
	_, err = dao.GetWaiterDao().Delete(id)
	if err == nil {
		// gCustomersCache.Remove(id)
		cache.Del(cache.GenerateKey(model.WaiterTableName, id))
	}
	return err
}
