package dao

import (
	"customer/dto"
	"customer/model"
)

type SalesOrderDao struct {
	// dao.BaseDao[model.SalesOrder]
}

func (s *SalesOrderDao) Find(f *dto.FindDto) (count int64, models []model.SalesOrder, err error) {
	return findDto[model.SalesOrder](f, model.SalesOrderTableName)
}
