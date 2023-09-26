package dao

import (
	"customer/dao"
	"customer/dto"
)

var customerDao = CustomerDao{}

func findDto[T any](f *dto.FindDto, tableName string) (count int64, models []T, err error) {
	if len(f.Keyword) > 0 {
		f.CustomerIds, err = customerDao.findIdsByKeyword(f.Keyword)
		if err != nil || len(f.CustomerIds) == 0 {
			return
		}
	}
	where := dao.FindReportDtoMakeWhere(f)
	return dao.FindWhere[T](where, f.Page, f.PageSize, f.Order, tableName)
}
