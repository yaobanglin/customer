package biz

import (
	"customer/cache"
)

func CustomerFindAccountIdsByCustomerId(customerId int64) (ids []int64, err error) {
	groupIds, err := clientAccountGroupAccountIdsByGroupId(customerId)
	ids = append(ids, groupIds...)
	return
}

func clientAccountGroupAccountIdsByGroupId(customerId int64) (ids []int64, err error) {
	m := CustomerFindById(customerId)
	if m != nil {
		clientAccount := ClientAccountFindById(m.ClientAccountId)
		if clientAccount != nil {
			key := cache.GenerateKey("client:account:group", clientAccount.GroupId, "account", "ids")
			ids2, _ := cache.Get[[]int64](key, func() (*[]int64, int32) {
				dbIds, err1 := ClientAccountGroupAccountIdsByGroupId(clientAccount.GroupId)
				err = err1
				return &dbIds, DefaultCacheTimeout
			})
			if ids2 == nil || len(*ids2) == 0 {
				ids = append(ids, clientAccount.Id)
			} else {
				ids = append(ids, *ids2...)
			}
		}
	}
	return
}
