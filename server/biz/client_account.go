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

func ClientAccountGroupAccountIdsByGroupId(groupId int64) (ids []int64, err error) {
	return dao.GetClientAccountDao().FindGroupAccountIdsByGroupId(groupId)
}
