package dao

import (
	"customer/dao"
	"customer/model"
	"time"

	"github.com/haming123/wego/worm"
)

type customerClientAccountDao struct {
	dao.BaseDao[model.CustomerClientAccount]
	dao.CreateDao[model.CustomerClientAccount]
}

func (d *customerClientAccountDao) Create(m *model.CustomerClientAccount) (id int64, err error) {
	dao.Transactions(func(tx *worm.DbSession) error {
		id, err = d.CreateTx(tx, m)
		return err
	})
	return
}

func (dao *customerClientAccountDao) CreateTx(tx *worm.DbSession, m *model.CustomerClientAccount) (int64, error) {
	m.Updated = time.Now()
	m.Created = time.Now()
	m.Status = model.CustomerStatusOn
	return tx.Model(m).Insert()
}

func (s *customerClientAccountDao) FindAccountIdsByCustomerId(customerId int64) (ids []int64, err error) {
	return worm.Table(model.CustomerClientAccountTableName).
		Select("account_id").
		And(dao.SQL_CUSTOMER_ID_EQUAL, customerId).
		And(dao.SQL_STATUS_EQUAL, model.CustomerStatusOn).
		FindInt()
}
