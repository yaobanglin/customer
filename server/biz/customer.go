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
	// if id == 0 {
	// 	return nil
	// }
	// key := cache.GenerateKey(model.CustomerTableName, id)
	// m, _ = cache.Get(key, func() (*model.Customer, int32) {
	// 	m = dao.GetCustomerDao().FindById(id)
	// 	if m != nil {
	// 		cache.Set(cache.GenerateKey(model.CustomerTableName, m.UniqueId), m.Id, DefaultCacheTimeout)
	// 	}
	// 	return m, DefaultCacheTimeout
	// })
	// return
	// customer, ok := gCustomersCache.Get(id)
	// if ok {
	// 	return customer
	// }
	// customer = dao.GetCustomerDao().FindById(id)
	// if customer != nil {
	// 	gCustomersCache.Put(id, customer, DefaultCacheTimeout)
	// } else { //防攻击
	// 	gCustomersCache.Put(id, nil, BadCacheTimeout)
	// }
	// return customer
}

func CustomerFindByUniqueId(uniqueId string) (m *model.Customer) {
	// if len(uniqueId) == 0 {
	// 	return nil
	// }
	// key := cache.GenerateKey(model.CustomerTableName, uniqueId)
	// id := cache.GetInt64(key, -1)
	// if id == -1 {
	// 	m = dao.GetCustomerDao().FindByUniqueId(uniqueId)
	// 	if m != nil {
	// 		cache.Set(key, m.Id, DefaultCacheTimeout)
	// 		cache.Set(cache.GenerateKey(model.CustomerTableName, m.Id), m, DefaultCacheTimeout)
	// 	} else {
	// 		cache.Set(key, 0, BadCacheTimeout)
	// 	}
	// 	return
	// }
	// return CustomerFindById(id)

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
		// gCustomersCache.Remove(id)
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
		// gCustomerIdsCache.Remove(customer.UniqueId)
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
