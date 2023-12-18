package dao

import (
	"customer/sync"
)

var gKeyLock = sync.NewLocalKeyLock()
var gCustomerDao = &customerDao{}
var gPaymentDao = &paymentDao{}
var gSalesOrderDao = &salesOrderDao{}
var gWaiterDao = &waiterDao{}
var gClientAuthDao = &clientAuthDao{}
var gClientAccountDao = &clientAccountDao{}
var gCustomerClientAccountDao = &customerClientAccountDao{}
var gSalesCardDao = &salesCardDao{}

func GetCustomerDao() *customerDao {
	return gCustomerDao
}

func GetWaiterDao() *waiterDao {
	return gWaiterDao
}

func GetSalesOrderDao() *salesOrderDao {
	return gSalesOrderDao
}

func GetPaymentDao() *paymentDao {
	return gPaymentDao
}

func GetClientAuthDao() *clientAuthDao {
	return gClientAuthDao
}

func GetClientAccountDao() *clientAccountDao {
	return gClientAccountDao
}

func GetCustomerClientAccountDao() *customerClientAccountDao {
	return gCustomerClientAccountDao
}

func GetKeyLock() sync.IKeyLock {
	return gKeyLock
}

func GetSalesCardDao() *salesCardDao {
	return gSalesCardDao
}
