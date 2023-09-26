package dao

import (
	"customer/dao"
	"customer/model"
	"fmt"

	"github.com/haming123/wego/worm"
)

type paymentDao struct {
	dao.BaseDao[model.Payment]
	dao.CreateDao[model.Payment]
}

func (s *paymentDao) FindWaitPayment(customerId int64) (bool, error) {
	lockKey := fmt.Sprintf("customer_%d", customerId)
	gKeyLock.Lock(lockKey)
	defer func() {
		gKeyLock.Unlock(lockKey)
	}()
	return worm.Model(&model.Payment{}).
		Where(dao.SQL_CUSTOMER_ID_EQUAL, customerId).
		And("status != ?", model.PaymentComplete).
		Get()
}
