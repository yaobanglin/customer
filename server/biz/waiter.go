package biz

import (
	"customer/cache"
	"customer/model"
	"customer/server/dao"
	"errors"
)

func WaiterFindByUniqueId(uniqueId string) (m *model.Waiter) {
	// if len(uniqueId) == 0 {
	// 	return nil
	// }
	// key := cache.GenerateKey(model.WaiterTableName, uniqueId)
	// id := cache.GetInt64(key, -1)
	// if id == -1 {
	// 	m = dao.GetWaiterDao().FindByUniqueId(uniqueId)
	// 	if m != nil {
	// 		cache.Set(key, m.Id, DefaultCacheTimeout)
	// 		cache.Set(cache.GenerateKey(model.WaiterTableName, m.Id), m, DefaultCacheTimeout)
	// 	} else {
	// 		cache.Set(key, 0, BadCacheTimeout)
	// 	}
	// 	return
	// }
	// return WaiterFindById(id)
	return cacheModelFindByUniqueId[model.Waiter](uniqueId,
		model.WaiterTableName,
		dao.GetWaiterDao(),
		func(m *model.Waiter) int64 {
			return m.Id
		})
}

func WaiterFindById(id int64) (m *model.Waiter) {
	return cacheModelFindById[model.Waiter](id, model.WaiterTableName, dao.GetWaiterDao())
}

func WaiterUpName(name, alias, uniqueId string) (int64, error) {
	m := WaiterFindByUniqueId(uniqueId)
	if m == nil {
		return 0, errors.New("not exist")
	}
	rows, err := dao.GetWaiterDao().UpdateName(name, alias, uniqueId)
	if err == nil {
		cache.Del(cache.GenerateKey(model.WaiterTableName, m.Id))
	}
	return rows, err
}
