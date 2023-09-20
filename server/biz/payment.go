package biz

import (
	"customer/model"
	"customer/server/dao"
)

func PaymentCreate(payment *model.Payment) (id int64, err error) {
	payment.Status = model.PaymentWait
	return dao.GetPaymentDao().Create(payment)
}

func PaymentFindWait(customerId int64) (bool, error) {
	return dao.GetPaymentDao().FindWaitPayment(customerId)
}
