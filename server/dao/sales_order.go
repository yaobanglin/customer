package dao

import (
	"customer/model"
	"customer/server/dto"
	"errors"
	"fmt"
	"time"

	"github.com/haming123/wego/worm"
)

type salesOrderDal struct {
	BaseDao[model.SalesOrder]
}

func (s *salesOrderDal) Create(salesOrder *model.SalesOrder) (id int64, err error) {
	salesOrder.Created = time.Now()
	salesOrder.Updated = salesOrder.Created
	// salesOrder.Amount = salesOrder.Price * float64(salesOrder.Num)
	salesOrder.Status = model.SalesOrderNotSettled
	err = transactions(func(tx *worm.DbSession) error {
		lockKey := fmt.Sprintf("customer_%d", salesOrder.CustomerId)
		gKeyLock.Lock(lockKey)
		defer func() {
			gKeyLock.Unlock(lockKey)
		}()
		id, err = tx.Model(salesOrder).Insert()
		if err != nil {
			return err
		}
		salesOrder.Id = id
		customerService := &customerDal{}
		_, err = customerService.AddAmountTx(tx, salesOrder.CustomerId, -salesOrder.Amount)
		if err != nil {
			return err
		}
		return nil
	})
	return
}

func (s *salesOrderDal) CancelOrder(salesOrder *model.SalesOrder) error {
	if salesOrder.Status != model.SalesOrderNotSettled {
		return errors.New("Settled or cancelled")
	}
	salesOrder.Status = model.SalesOrderCancel
	salesOrder.Updated = time.Now()
	err := transactions(func(tx *worm.DbSession) error {
		_, err1 := tx.Model(salesOrder).ID(salesOrder.Id).OmitALL().AddField("status", "update_time").Update()
		if err1 != nil {
			return err1
		}
		_, err1 = gCustomerDao.AddAmountTx(tx, salesOrder.CustomerId, salesOrder.Amount)
		if err1 != nil {
			return err1
		}
		return nil
	})
	return err
}

func (s *salesOrderDal) CancelLastOrder(customerId int64, createId int64) (*model.SalesOrder, error) {
	salesOrder := &model.SalesOrder{}
	has, err := worm.Model(salesOrder).Where(SQL_CUSTOMER_ID_EQUAL, customerId).
		And("create_id = ?", createId).
		And(SQL_STATUS_EQUAL, model.SalesOrderNotSettled).
		OrderBy("id desc").
		Get()
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, errors.New("not exist")
	}
	// salesOrder.Status = model.SalesOrderCancel
	// salesOrder.Updated = time.Now()
	// err = transactions(func(tx *worm.DbSession) error {
	// 	_, err = tx.Model(salesOrder).ID(salesOrder.Id).OmitALL().AddField("status", "update_time").Update()
	// 	if err != nil {
	// 		return err
	// 	}
	// 	_, err = gCustomerDao.AddAmountTx(tx, salesOrder.CustomerId, salesOrder.Amount)
	// 	if err != nil {
	// 		return err
	// 	}
	// 	return nil
	// })
	err = s.CancelOrder(salesOrder)
	return salesOrder, err
}

func (s *salesOrderDal) Settlement(customerId int64) (int64, error) {
	salesOrder := &model.SalesOrder{
		Status:  model.SalesOrderSettled,
		Updated: time.Now(),
	}
	rows, err := worm.Model(salesOrder).
		Where(SQL_CUSTOMER_ID_EQUAL, customerId).
		And(SQL_STATUS_EQUAL, model.SalesOrderNotSettled).
		OmitALL().
		AddField("status", "update_time").
		Update()
	if err != nil {
		return 0, err
	}
	return rows, nil
}

func (s *salesOrderDal) SettlementAll() (int64, error) {
	salesOrder := &model.SalesOrder{
		Status:  model.SalesOrderSettled,
		Updated: time.Now(),
	}
	rows, err := worm.Model(salesOrder).
		Where(SQL_STATUS_EQUAL, model.SalesOrderNotSettled).
		OmitALL().
		AddField("status", "update_time").
		Update()
	if err != nil {
		return 0, err
	}
	return rows, nil
}

func (s *salesOrderDal) StatNotSettled(customerId int64) ([]model.SalesOrder, error) {
	salesOrders := []model.SalesOrder{}
	err := worm.Table(model.SalesOrderTableName).
		Select("product", "price", "sum(num) as num", "sum(amount) as amount").
		Where(SQL_CUSTOMER_ID_EQUAL, customerId).
		And(SQL_STATUS_EQUAL, model.SalesOrderNotSettled).
		GroupBy("product,price").OrderBy("product").FindModel(&salesOrders)
	return salesOrders, err
}
func (s *salesOrderDal) StatNotSettledAmount(customerId int64) float64 {
	amounts, _ := worm.Table(model.SalesOrderTableName).
		Select("sum(amount)").
		Where(SQL_CUSTOMER_ID_EQUAL, customerId).
		And(SQL_STATUS_EQUAL, model.SalesOrderNotSettled).
		GroupBy("customer_id").
		FindFloat()
	if len(amounts) > 0 {
		return amounts[0]
	}
	return 0.0
}

func (s *salesOrderDal) Find(f *dto.FindDto) (count int64, models []model.SalesOrder, err error) {
	return findDto[model.SalesOrder](f, model.SalesOrderTableName)
}

func (s *salesOrderDal) NotSettledCustomerIds() ([]int64, error) {
	return worm.Table(model.SalesOrderTableName).
		Select("customer_id").
		Where("status = ?", 1).
		GroupBy("customer_id").
		FindInt()
}
