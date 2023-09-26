package dao

import (
	"customer/dao"
	"customer/model"
)

type clientAuthDao struct {
	dao.UniqueIdDao[model.ClientAuth]
}
