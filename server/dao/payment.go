package dao

import (
	"customer/model"
	"customer/server/dto"
	"errors"
	"fmt"
	"time"

	"github.com/haming123/wego/worm"
)

type paymentDal struct {
	BaseDao[model.Payment]
}

func (s *paymentDal) Create(payment *model.Payment) (id int64, err error) {
	payment.Updated = time.Now()
	payment.Created = time.Now()
	return worm.Model(payment).Insert()
}

func (s *paymentDal) FindWaitPayment(customerId int64) (bool, error) {
	lockKey := fmt.Sprintf("customer_%d", customerId)
	gKeyLock.Lock(lockKey)
	defer func() {
		gKeyLock.Unlock(lockKey)
	}()
	return worm.Model(&model.Payment{}).
		Where(SQL_CUSTOMER_ID_EQUAL, customerId).
		And("status != ?", model.PaymentComplete).
		Get()
}

func (s *paymentDal) Receiving(id int64, finance string) (int64, error) {
	payment := &model.Payment{
		Status:  model.PaymentReceiving,
		Updated: time.Now(),
		Finance: finance,
	}
	return worm.Model(payment).
		ID(id).
		And(SQL_STATUS_EQUAL, model.PaymentWait).
		OmitALL().
		AddField("status", "update_time", "finance").
		Update()
}

func (s *paymentDal) PayConfirmAmount(payment *model.Payment) (rows int64, err error) {
	payment.Status = model.PaymentComplete
	payment.Updated = time.Now()
	dbPayment := s.FindById(payment.Id)
	if dbPayment == nil || dbPayment.Status == model.PaymentComplete {
		return 0, errors.New("Does not exist or has been processed")
	}
	payment.CustomerId = dbPayment.CustomerId
	transactions(func(tx *worm.DbSession) error {
		lockKey := fmt.Sprintf("customer_%d", payment.CustomerId)
		gKeyLock.Lock(lockKey)
		defer func() {
			gKeyLock.Unlock(lockKey)
		}()
		payment.BeforeAmount, err = gCustomerDao.FindAmount(payment.CustomerId)
		if err != nil {
			return err
		}
		rows, err = tx.Model(payment).
			ID(payment.Id).
			AndExp(worm.SQLW(SQL_STATUS_EQUAL, model.PaymentReceiving).Or(SQL_STATUS_EQUAL, model.PaymentWait)).
			OmitALL().
			AddField("status", "update_time", "pay_amount", "note", "voucher", "before_amount", "finance").
			Update()
		if err != nil {
			return err
		}
		if rows == 0 {
			return errors.New("not exist")
		}
		var rows1 int64 = 0
		rows1, err = gCustomerDao.AddAmountTx(tx, payment.CustomerId, payment.PayAmount)
		if err != nil {
			return err
		}
		rows = rows + rows1
		return err
	})
	return
}
func (s *paymentDal) Find(f *dto.FindDto) (count int64, models []model.Payment, err error) {
	return findDto[model.Payment](f, model.PaymentTableName)
}

func (s *paymentDal) FindWaitAndReceiving(finance string, lastId int64) (models []model.Payment, err error) {

	table := worm.Table(model.PaymentTableName).
		Select("*")
	if lastId > 0 {
		table.And("id > ?", lastId)
	}
	table.AndExp(worm.SQLW(SQL_STATUS_EQUAL, model.PaymentWait).
		OrExp(worm.SQLW(SQL_STATUS_EQUAL, model.PaymentReceiving).And("finance = ? ", finance)))

	err = table.FindModel(&models)
	return
}

func (s *paymentDal) CreateAndConfirm(payment *model.Payment) (rows int64, err error) {
	payment.Status = model.PaymentComplete
	payment.OrderNo = fmt.Sprintf("%v", time.Now().UnixNano())
	payment.Updated = time.Now()
	payment.Created = time.Now()
	lockKey := fmt.Sprintf("customer_%d", payment.CustomerId)
	gKeyLock.Lock(lockKey)
	defer gKeyLock.Unlock(lockKey)
	payment.BeforeAmount, err = gCustomerDao.FindAmount(payment.CustomerId)
	if err != nil {
		return
	}
	transactions(func(tx *worm.DbSession) error {
		rows, err = tx.Model(payment).Insert()
		if err != nil {
			return err
		}
		var rows1 int64 = 0
		rows1, err = gCustomerDao.AddAmountTx(tx, payment.CustomerId, payment.PayAmount)
		if err != nil {
			return err
		}
		rows = rows + rows1
		return err
	})
	return
}
