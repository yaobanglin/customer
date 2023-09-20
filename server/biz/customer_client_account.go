package biz

import (
	"customer/server/dao"
)

func CustomerFindAccountIdsByCustomerId(customerId int64) (ids []int64, err error) {
	ids, err = dao.GetCustomerClientAccountDao().FindAccountIdsByCustomerId(customerId)
	m := CustomerFindById(customerId)
	if m != nil {
		ids = append(ids, m.ClientAccountId)
	}
	return
}
