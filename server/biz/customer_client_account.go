package biz

import (
	"customer/cache"
	"customer/utils"
)

func CustomerFindAccountIdsByCustomerId(customerId int64) (ids []int64, err error) {
	if utils.EnvBool("MULTI_ACCOUNT_ENABLE", false) {
		groupAccountIds, err1 := clientAccountGroupAccountIdsByGroupId(customerId)
		ids = append(ids, groupAccountIds...)
		err = err1
	} else {
		m := CustomerFindById(customerId)
		if m != nil {
			ids = append(ids, m.ClientAccountId)
		}
	}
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
