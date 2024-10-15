package dao

import (
	"customer/dto"

	"github.com/haming123/wego/worm"
)

func Transactions(f func(tx *worm.DbSession) error) error {
	tx := worm.NewSession()
	tx.TxBegin()
	err := f(tx)
	if err != nil {
		tx.TxRollback()
		return err
	}
	tx.TxCommit()
	return nil
}

func FindReportDtoMakeWhere(f *dto.FindDto) *worm.DbWhere {
	where := worm.SQLW("")
	if f.CustomerIds != nil {
		where.AndIn("customer_id", f.CustomerIds)
	}
	if f.StartTime != nil {
		where.And(SQL_CREATE_TIME_GREATER_THAN_EQUAL, f.StartTime)
	}
	if f.EndTime != nil {
		where.And(SQL_CREATE_TIME_LESS_THAN, f.EndTime)
	}
	if f.Status != nil {
		where.And(SQL_STATUS_EQUAL, f.Status)
	}
	return where
}

// func findWhere[T any](where *worm.DbWhere, page, pageSize int64, order, tableName string) (count int64, models []T, err error) {
// 	table := worm.Table(tableName).SetWhere(where)
// 	return find[T](table, page, pageSize, order)
// }

func find[T any](table *worm.DbTable, page, pageSize int64, order string, fileds ...string) (count int64, models []T, err error) {
	var counts []int64
	counts, err = table.Select("count(0)").FindInt()
	if err != nil || len(counts) == 0 || counts[0] == 0 {
		return
	}
	count = counts[0]
	if len(fileds) == 0 {
		table = table.Select("*")
	} else {
		table = table.Select(fileds...)
	}
	if len(order) > 0 {
		table.OrderBy(order)
	}
	if page > 0 {
		table.Offset((page - 1) * pageSize)
	}
	if pageSize > 0 {
		table.Limit(pageSize)
	}
	err = table.FindModel(&models)
	return
}

func FindWhere[T any](where *worm.DbWhere, page, pageSize int64, order, tableName string) (count int64, models []T, err error) {
	table := worm.Table(tableName).SetWhere(where)
	return find[T](table, page, pageSize, order)
}

func Find[T any](table *worm.DbTable, page, pageSize int64, order string, fileds ...string) (count int64, models []T, err error) {
	var counts []int64
	counts, err = table.Select("count(0)").FindInt()
	if err != nil || len(counts) == 0 || counts[0] == 0 {
		return
	}
	count = counts[0]
	if len(fileds) == 0 {
		table = table.Select("*")
	} else {
		table = table.Select(fileds...)
	}
	if len(order) > 0 {
		table.OrderBy(order)
	}
	if page > 0 {
		table.Offset((page - 1) * pageSize)
	}
	if pageSize > 0 {
		table.Limit(pageSize)
	}
	err = table.FindModel(&models)
	return
}

const SQL_STATUS_EQUAL = "status = ? "

const SQL_CUSTOMER_ID_EQUAL = "customer_id = ?"
const SQL_CREATE_TIME_GREATER_THAN_EQUAL = "create_time >= ?"
const SQL_CREATE_TIME_LESS_THAN = "create_time < ?"
