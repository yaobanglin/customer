package dao

import (
	"customer/model"
	"customer/server/dto"
	"errors"
	"fmt"
	"time"

	"github.com/haming123/wego/worm"
)

type customerDal struct {
	uniqueIdDao[model.Customer]
}

func (s *customerDal) FindByUniqueId(uniqueId string) *model.Customer {
	customer := &model.Customer{}
	ok, err := worm.Model(customer).Where("unique_id = ?", uniqueId).Get()
	if err == nil && ok {
		return customer
	}
	return nil
}

func (s *customerDal) Create(customer *model.Customer, amount float64) (id int64, err error) {
	customer.Updated = time.Now()
	customer.Created = time.Now()
	customer.Status = model.CustomerStatusOn
	transactions(func(tx *worm.DbSession) error {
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
		// _, err = GetCustomerClientAccountDao().CreateTx(tx, &model.CustomerClientAccount{
		// 	CustomerId: id,
		// 	AccountId:  customer.ClientAccountId,
		// })
		return err
	})
	return
}

func (s *customerDal) Update(customer *model.Customer) error {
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

func (s *customerDal) UpdateStatus(status int16, id int64) error {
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

func (s *customerDal) UpdateName(name string, id int64) (int64, error) {
	result, err := worm.SQL("update "+model.CustomerTableName+" set name = ? , update_time= ?  where id = ?",
		name, time.Now(), id).Exec()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *customerDal) AddAmountTx(tx *worm.DbSession, id int64, amount float64) (int64, error) {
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

func (s *customerDal) FindCustomerAmount(id int64) (*model.CustomerAmount, error) {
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

func (s *customerDal) FindAmount(id int64) (float64, error) {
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

func (s *customerDal) findDtoToWhere(f *dto.FindDto, isJoin bool) *worm.DbWhere {
	where := worm.SQLW("")
	if f.Type != nil {
		if *f.Type != 0 {
			where.And("type = ?", f.Type)
		} else {
			where.And("status = ?", model.CustomerStatusOff)
		}
	}
	if f.StartTime != nil {
		if isJoin {
			where.And("b.update_time >= ?", f.StartTime)
		} else {
			where.And("update_time >= ?", f.StartTime)
		}
	}
	if f.EndTime != nil {
		if isJoin {
			where.And("b.update_time < ?", f.StartTime)
		} else {
			where.And("update_time < ?", f.StartTime)
		}
	}
	if len(f.Keyword) > 0 {
		f.Keyword = "%" + f.Keyword + "%"
		where.AndExp(worm.SQLW("name like ? ", f.Keyword).Or("unique_id like ? ", f.Keyword))
	}
	return where
}
func (s *customerDal) Find(f *dto.FindDto) (count int64, models []model.Customer, err error) {
	where := s.findDtoToWhere(f, false)
	return findWhere[model.Customer](where, f.Page, f.PageSize, "update_time desc", model.CustomerTableName)
}

func (s *customerDal) FindJoinAmount(f *dto.FindDto) (count int64, models []model.Customer1, err error) {
	where := s.findDtoToWhere(f, true)
	table := worm.Table(model.CustomerTableName+" AS a").
		Join("customer_amounts", "AS b", "a.id = b.id").
		SetWhere(where)
	return find[model.Customer1](table, f.Page, f.PageSize, f.Order, "a.id as id",
		"a.unique_id as unique_id",
		"a.name as name",
		"a.type as type",
		"a.group_id as group_id",
		"a.status as status",
		"a.create_time as create_time",
		"b.update_time as update_time",
		"b.amount as amount")
}

func (s *customerDal) findIdsByKeyword(keywork string) ([]int64, error) {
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

func (s *customerDal) SettledIds() ([]int64, error) {
	return worm.Table(model.CustomerTableName).
		Select("id").
		Where("status = ?", model.CustomerStatusOn).
		FindInt()
}
