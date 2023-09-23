package dao

import (
	"customer/model"
	"time"

	"github.com/haming123/wego/worm"
)

type customerClientAccountDal struct {
	BaseDao[model.CustomerClientAccount]
	createDao[model.CustomerClientAccount]
}

func (dao *customerClientAccountDal) Create(m *model.CustomerClientAccount) (id int64, err error) {
	transactions(func(tx *worm.DbSession) error {
		id, err = dao.CreateTx(tx, m)
		return err
	})
	return
}

func (dao *customerClientAccountDal) CreateTx(tx *worm.DbSession, m *model.CustomerClientAccount) (int64, error) {
	m.Updated = time.Now()
	m.Created = time.Now()
	m.Status = model.CustomerStatusOn
	return tx.Model(m).Insert()
}

func (dao *customerClientAccountDal) FindAccountIdsByCustomerId(customerId int64) (ids []int64, err error) {
	return worm.Table(model.CustomerClientAccountTableName).
		Select("account_id").
		And(SQL_CUSTOMER_ID_EQUAL, customerId).
		And(SQL_STATUS_EQUAL, model.CustomerStatusOn).
		FindInt()
}
