package dao

import (
	"customer/dao"
	"customer/dto"
	"customer/model"
	"errors"
	"fmt"
	"time"

	"github.com/haming123/wego/worm"
)

type CustomerDao struct {
	dao.UniqueIdDao[model.Customer]
}

func (s *CustomerDao) findIdsByKeyword(keywork string) ([]int64, error) {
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

func (s *CustomerDao) FindAmount(id int64) (float64, error) {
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

func (s *CustomerDao) FindCustomerAmount(id int64) (*model.CustomerAmount, error) {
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

func (s *CustomerDao) findDtoToWhere(f *dto.FindDto, isJoin bool) *worm.DbWhere {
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
func (s *CustomerDao) Find(f *dto.FindDto) (count int64, models []model.Customer, err error) {
	where := s.findDtoToWhere(f, false)
	return dao.FindWhere[model.Customer](where, f.Page, f.PageSize, "update_time desc", model.CustomerTableName)
}

func (s *CustomerDao) FindJoinAmount(f *dto.FindDto) (count int64, models []model.Customer1, err error) {
	where := s.findDtoToWhere(f, true)
	table := worm.Table(model.CustomerTableName+" AS a").
		Join("customer_amounts", "AS b", "a.id = b.id").
		SetWhere(where)
	return dao.Find[model.Customer1](table, f.Page, f.PageSize, f.Order, "a.id as id",
		"a.unique_id as unique_id",
		"a.name as name",
		"a.type as type",
		"a.group_id as group_id",
		"a.status as status",
		"a.create_time as create_time",
		"b.update_time as update_time",
		"b.amount as amount")
}

func (s *CustomerDao) Update(customer *model.Customer) error {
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

func (s *CustomerDao) AddAmountTx(tx *worm.DbSession, id int64, amount float64) (int64, error) {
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

func (s *CustomerDao) CreateAmountSnapshot() error {
	return dao.Transactions(func(tx *worm.DbSession) error {
		_, err := tx.DB().Exec("INSERT INTO customer_amount_snapshots(customer_id,amount,update_time) SELECT id,amount,update_time FROM customer_amounts")
		return err
	})
}

func (s *CustomerDao) FindAmountSnapshot(date time.Time) (models []model.Customer1, err error) {
	table := worm.Table(model.CustomerTableName+" AS a").
		Join("customer_amount_snapshots", "AS b", "a.id = b.customer_id").
		Where("b.create_time > ?", date.Format("2006-01-02")).
		And("b.create_time < ?", date.Add(time.Hour*24).Format("2006-01-02")).
		Select("a.id as id",
			"a.unique_id as unique_id",
			"a.name as name",
			"a.type as type",
			"a.group_id as group_id",
			"a.status as status",
			"b.create_time as create_time",
			"b.update_time as update_time",
			"b.amount as amount").OrderBy("a.status desc,b.amount,a.create_time desc")
	err = table.FindModel(&models)
	return
}
