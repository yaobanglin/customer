package dao

import (
	"customer/dao"
	"customer/model"
	"errors"
	"fmt"
	"time"

	"github.com/haming123/wego/worm"
)

type salesOrderDao struct {
	dao.BaseDao[model.SalesOrder]
}

func (s *salesOrderDao) Create(salesOrder *model.SalesOrder) (id int64, err error) {
	err = dao.Transactions(func(tx *worm.DbSession) error {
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
		_, err = GetCustomerDao().AddAmountTx(tx, salesOrder.CustomerId, -salesOrder.Amount)
		if err != nil {
			return err
		}
		return nil
	})
	return
}

func (s *salesOrderDao) CancelOrder(salesOrder *model.SalesOrder) error {
	if salesOrder.Status != model.SalesOrderNotSettled {
		return errors.New("Settled or cancelled")
	}
	salesOrder.Status = model.SalesOrderCancel
	salesOrder.Updated = time.Now()
	err := dao.Transactions(func(tx *worm.DbSession) error {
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

func (s *salesOrderDao) CancelLastOrder(customerId int64, createId int64) (*model.SalesOrder, error) {
	salesOrder := &model.SalesOrder{}
	has, err := worm.Model(salesOrder).Where(dao.SQL_CUSTOMER_ID_EQUAL, customerId).
		And("create_id = ?", createId).
		And(dao.SQL_STATUS_EQUAL, model.SalesOrderNotSettled).
		OrderBy("id desc").
		Get()
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, errors.New("not exist")
	}
	err = s.CancelOrder(salesOrder)
	return salesOrder, err
}

func (s *salesOrderDao) Settlement(customerId int64) (int64, error) {
	salesOrder := &model.SalesOrder{
		Status:  model.SalesOrderSettled,
		Updated: time.Now(),
	}
	rows, err := worm.Model(salesOrder).
		Where(dao.SQL_CUSTOMER_ID_EQUAL, customerId).
		And(dao.SQL_STATUS_EQUAL, model.SalesOrderNotSettled).
		OmitALL().
		AddField("status", "update_time").
		Update()
	if err != nil {
		return 0, err
	}
	return rows, nil
}

func (s *salesOrderDao) SettlementAll() (int64, error) {
	salesOrder := &model.SalesOrder{
		Status:  model.SalesOrderSettled,
		Updated: time.Now(),
	}
	rows, err := worm.Model(salesOrder).
		Where(dao.SQL_STATUS_EQUAL, model.SalesOrderNotSettled).
		OmitALL().
		AddField("status", "update_time").
		Update()
	if err != nil {
		return 0, err
	}
	return rows, nil
}

func (s *salesOrderDao) StatNotSettled(customerId int64) ([]model.SalesOrder, error) {
	salesOrders := []model.SalesOrder{}
	err := worm.Table(model.SalesOrderTableName).
		Select("product", "price", "sum(num) as num", "sum(amount) as amount").
		Where(dao.SQL_CUSTOMER_ID_EQUAL, customerId).
		And(dao.SQL_STATUS_EQUAL, model.SalesOrderNotSettled).
		GroupBy("product,price").OrderBy("product").FindModel(&salesOrders)
	return salesOrders, err
}

func (s *salesOrderDao) GetSalesOrderByConfirmNo(customerId int64, confirmNo string, num int64, price float64) ([]model.SalesOrder, error) {
	salesOrders := []model.SalesOrder{}
	err := worm.Table(model.SalesOrderTableName).
		Select("*").
		Where(dao.SQL_CUSTOMER_ID_EQUAL, customerId).
		And("confirm_no = ?", confirmNo).
		And("num = ?", num).
		And("price = ?", price).
		FindModel(&salesOrders)
	return salesOrders, err
}

func (s *salesOrderDao) StatNotSettled1(customerId int64) ([]model.SalesOrder, error) {
	salesOrders := []model.SalesOrder{}
	err := worm.Table(model.SalesOrderTableName).
		Select("customer_id", "product", "price", "sum(num) as num", "sum(amount) as amount").
		Where(dao.SQL_CUSTOMER_ID_EQUAL, customerId).
		And(dao.SQL_STATUS_EQUAL, model.SalesOrderNotSettled).
		GroupBy("customer_id,product,price").OrderBy("product").FindModel(&salesOrders)
	return salesOrders, err
}

func (s *salesOrderDao) StatNotSettledAmount(customerId int64) float64 {
	amounts, _ := worm.Table(model.SalesOrderTableName).
		Select("sum(amount)").
		Where(dao.SQL_CUSTOMER_ID_EQUAL, customerId).
		And(dao.SQL_STATUS_EQUAL, model.SalesOrderNotSettled).
		GroupBy("customer_id").
		FindFloat()
	if len(amounts) > 0 {
		return amounts[0]
	}
	return 0.0
}

func (s *salesOrderDao) NotSettledCustomerIds() ([]int64, error) {
	return worm.Table(model.SalesOrderTableName).
		Select("customer_id").
		Where("status = ?", 1).
		GroupBy("customer_id").
		FindInt()
}
