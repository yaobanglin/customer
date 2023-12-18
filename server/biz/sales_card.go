package biz

import (
	"customer/model"
	"customer/server/dao"
	"time"
)

func SalesCardCreate(salesCard *model.SalesCard) (int64, error) {
	salesCard.Created = time.Now()
	salesCard.Updated = salesCard.Created
	return dao.GetSalesCardDao().Create(salesCard)
}

func GetSalesCardByOrderNo(customerId int64, confirmNo string) ([]model.SalesCard, error) {
	return dao.GetSalesCardDao().GetSalesCardByOrderNo(customerId, confirmNo)
}
