package biz

import (
	"customer/cache"
	"customer/model"
	"customer/server/dao"
	"errors"
	"time"
)

func CustomerFindById(id int64) (m *model.Customer) {
	return cacheModelFindById[model.Customer](id, model.CustomerTableName, dao.GetCustomerDao())
}

func CustomerFindByUniqueId(uniqueId string) (m *model.Customer) {
	return cacheModelFindByUniqueId[model.Customer](uniqueId,
		model.CustomerTableName,
		dao.GetCustomerDao(),
		func(m *model.Customer) int64 {
			return m.Id
		})
}

func CustomerFindAmount(id int64) (float64, error) {
	return dao.GetCustomerDao().FindAmount(id)
}

func CustomerUpStatus(status int16, id int64) error {
	err := dao.GetCustomerDao().UpdateStatus(status, id)
	if err == nil {
		cache.Del(cache.GenerateKey(model.CustomerTableName, id))
	}
	return err
}

func CustomerCreate(customer *model.Customer, amount float64) (id int64, err error) {
	customer.Updated = time.Now()
	customer.Created = time.Now()
	customer.Status = model.CustomerStatusOn
	id, err = dao.GetCustomerDao().Create(customer, amount)
	if err == nil {
		if err == nil {
			cache.Del(cache.GenerateKey(model.CustomerTableName, customer.UniqueId),
				cache.GenerateKey(model.CustomerTableName, id))
		}
	}
	return
}

func CustomerUpName(name, uniqueId string) (int64, error) {
	m := CustomerFindByUniqueId(uniqueId)
	if m == nil {
		return 0, errors.New("not exist")
	}
	m.Name = name
	rows, err := dao.GetCustomerDao().UpdateName(name, m.Id)
	if err == nil {
		cache.Del(cache.GenerateKey(model.CustomerTableName, m.Id))
	}
	return rows, err
}

func CustomerUpdate(customer *model.Customer) error {
	err := dao.GetCustomerDao().Update(customer)
	if err == nil {
		cache.Del(cache.GenerateKey(model.CustomerTableName, customer.Id))
	}
	return err
}
