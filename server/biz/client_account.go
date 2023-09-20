package biz

import (
	"customer/cache"
	"customer/model"
	"customer/server/dao"
)

func ClientAccountFindById(id int64) (m *model.ClientAccount) {
	return cacheModelFindById[model.ClientAccount](id, model.ClientAccountTableName, dao.GetClientAccountDao())
}

func ClientAccountFindByUniqueId(uniqueId string) (m *model.ClientAccount) {
	// if len(uniqueId) == 0 {
	// 	return nil
	// }
	// key := cache.GenerateKey(model.ClientAccountTableName, uniqueId)
	// id := cache.GetInt64(key, -1)
	// if id == -1 {
	// 	m = dao.GetClientAccountDao().FindByUniqueId(uniqueId)
	// 	if m != nil {
	// 		cache.Set(key, m.Id, DefaultCacheTimeout)
	// 		cache.Set(cache.GenerateKey(model.ClientAccountTableName, m.Id), m, DefaultCacheTimeout)
	// 	} else {
	// 		cache.Set(key, 0, BadCacheTimeout)
	// 	}
	// 	return
	// }
	// return ClientAccountFindById(id)

	return cacheModelFindByUniqueId[model.ClientAccount](uniqueId,
		model.ClientAccountTableName,
		dao.GetClientAccountDao(),
		func(m *model.ClientAccount) int64 {
			return m.Id
		})
}

func ClientAccountOnline(id int64) (rows int64, err error) {
	rows, err = dao.GetClientAccountDao().Online(id)
	if err == nil && rows > 0 {
		cache.Del(cache.GenerateKey(model.ClientAccountTableName, id))
	}
	return
}

func ClientAccountOffline(id int64) (rows int64, err error) {
	rows, err = dao.GetClientAccountDao().Offline(id)
	if err == nil && rows > 0 {
		cache.Del(cache.GenerateKey(model.ClientAccountTableName, id))
	}
	return
}

func ClientAccountUpName(uniqueId, name string) (rows int64, err error) {
	rows, err = dao.GetClientAccountDao().UpName(uniqueId, name)
	return
}
