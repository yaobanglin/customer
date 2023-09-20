package biz

import (
	"customer/model"
	"customer/server/dao"
)

func ClientAuthById(id int64) (m *model.ClientAuth) {
	return cacheModelFindById[model.ClientAuth](id, model.ClientAuthTableName, dao.GetClientAuthDao())
}

func ClientAuthByUniqueId(uniqueId string) (m *model.ClientAuth) {
	// if len(uniqueId) == 0 {
	// 	return nil
	// }
	// key := cache.GenerateKey(model.ClientAuthTableName, uniqueId)
	// id := cache.GetInt64(key, -1)
	// if id == -1 {
	// 	m = dao.GetClientAuthDao().FindByUniqueId(uniqueId)
	// 	if m != nil {
	// 		cache.Set(key, m.Id, DefaultCacheTimeout)
	// 		cache.Set(cache.GenerateKey(model.ClientAuthTableName, m.Id), m, DefaultCacheTimeout)
	// 	} else {
	// 		cache.Set(key, 0, BadCacheTimeout)
	// 	}
	// 	return
	// }
	// return ClientAuthById(id)

	return cacheModelFindByUniqueId[model.ClientAuth](uniqueId,
		model.ClientAuthTableName,
		dao.GetClientAuthDao(),
		func(m *model.ClientAuth) int64 {
			return m.Id
		})
}
