package dao

import (
	"customer/dao"
	"customer/model"
	"errors"
	"fmt"
	"time"

	"github.com/haming123/wego/worm"
)

type customerDao struct {
	dao.UniqueIdDao[model.Customer]
}

func (s *customerDao) Create(customer *model.Customer, amount float64) (id int64, err error) {
	dao.Transactions(func(tx *worm.DbSession) error {
		id, err = tx.Model(customer).Insert()
		if err != nil {
			return err
		}
		customer.Id = id
		customerAmount := &model.CustomerAmount{
			Id:      id,
			Amount:  amount,
			Created: customer.Created,
			Updated: customer.Updated,
		}
		_, err = tx.Model(customerAmount).Insert()
		if err != nil {
			return err
		}
		return err
	})
	return
}

func (s *customerDao) Update(customer *model.Customer) error {
	filed := []string{"update_time"}
	customer.Updated = time.Now()
	if len(customer.Name) > 0 {
		filed = append(filed, "name")
	}
	filed = append(filed, "status")
	if customer.Type != 0 {
		filed = append(filed, "type")
	}
	if customer.ClientAccountId != 0 {
		filed = append(filed, "client_account_id")
	}
	if len(customer.Group) > 0 {
		filed = append(filed, "group_id")
	}
	_, err := worm.Model(customer).ID(customer.Id).OmitALL().AddField(filed...).Update()
	return err
}

func (s *customerDao) UpdateStatus(status int16, id int64) error {
	customer := &model.Customer{
		Updated: time.Now(),
		Status:  status,
	}
	_, err := worm.Model(customer).
		ID(id).
		OmitALL().
		AddField("update_time", "status").
		Update()
	return err
}

func (s *customerDao) UpdateName(name string, id int64) (int64, error) {
	result, err := worm.SQL("update "+model.CustomerTableName+" set name = ? , update_time= ?  where id = ?",
		name, time.Now(), id).Exec()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *customerDao) AddAmountTx(tx *worm.DbSession, id int64, amount float64) (int64, error) {
	result, err := tx.SQL("update "+model.CustomerAmountTableName+" set amount = amount + ? , update_time= ?  where id = ?",
		amount, time.Now(), id).Exec()
	if err != nil {
		return 0, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if rows == 0 {
		return 0, errors.New("update amount error")
	}
	return rows, nil
}

func (s *customerDao) FindCustomerAmount(id int64) (*model.CustomerAmount, error) {
	customerAmount := &model.CustomerAmount{}
	has, err := worm.Model(customerAmount).ID(id).Get()
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, fmt.Errorf("%d not exist", id)
	}
	return customerAmount, nil
}

func (s *customerDao) FindAmount(id int64) (float64, error) {
	customerAmount := &model.CustomerAmount{}
	has, err := worm.Model(customerAmount).ID(id).Get()
	if err != nil {
		return 0, err
	}
	if !has {
		return 0, fmt.Errorf("%d not exist", id)
	}
	return customerAmount.Amount, nil
}

func (s *customerDao) findIdsByKeyword(keywork string) ([]int64, error) {
	if len(keywork) > 0 {
		keywork = "%" + keywork + "%"
		return worm.Table(model.CustomerTableName).
			Select("id").
			And("name like ? ", keywork).
			Or("unique_id like ? ", keywork).
			FindInt()
	}
	return nil, nil
}

func (s *customerDao) SettledIds() ([]int64, error) {
	return worm.Table(model.CustomerTableName).
		Select("id").
		Where("status = ?", model.CustomerStatusOn).
		FindInt()
}
