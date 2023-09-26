package dao

import (
	"customer/dao"
	"customer/model"
	"time"

	"github.com/haming123/wego/worm"
)

type waiterDao struct {
	dao.UniqueIdDao[model.Waiter]
}

func (s *waiterDao) UpdateName(name, alias, uniqueId string) (int64, error) {
	result, err := worm.SQL("update waiters set name = ? , update_time= ?  where unique_id = ? or unique_id = ?",
		name, time.Now(), uniqueId, alias).Exec()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
