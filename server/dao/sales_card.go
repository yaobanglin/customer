package dao

import (
	"customer/dao"
	"customer/model"

	"github.com/haming123/wego/worm"
)

type salesCardDao struct {
	dao.CreateDao[model.SalesCard]
}

func (salesCardDao *salesCardDao) GetSalesCardByOrderNo(customerId int64, confirmNo string) ([]model.SalesCard, error) {
	salesCards := []model.SalesCard{}
	err := worm.Table(model.SalesCardTableName).
		Select("*").
		Where(dao.SQL_CUSTOMER_ID_EQUAL, customerId).
		And("confirm_no = ?", confirmNo).FindModel(&salesCards)
	return salesCards, err
}
