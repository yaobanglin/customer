package biz

import (
	"customer/cache"
	"customer/server/dao"
)

func CustomerFindAccountIdsByCustomerId(customerId int64) (ids []int64, err error) {
	key := cache.GenerateKey("customers", customerId, "account", "ids")
	ids2, _ := cache.Get[[]int64](key, func() (*[]int64, int32) {
		ids1, err1 := customerFindDBAccountIdsByCustomerId(customerId)
		err = err1
		return &ids1, 60 * 60 * 24
	})
	if ids2 != nil {
		ids = append(ids, *ids2...)
	}
	return
}

func customerFindDBAccountIdsByCustomerId(customerId int64) (ids []int64, err error) {
	ids, err = dao.GetCustomerClientAccountDao().FindAccountIdsByCustomerId(customerId)
	m := CustomerFindById(customerId)
	if m != nil {
		clientAccount := ClientAccountFindById(m.ClientAccountId)
		if clientAccount != nil {
			ids1, _ := ClientAccountGroupAccountIdsByGroupId(clientAccount.GroupId)
			ids = append(ids, ids1...)

		} else {
			ids = append(ids, m.ClientAccountId)
		}
	}
	return
}
