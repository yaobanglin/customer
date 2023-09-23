package dao

import (
	"customer/model"
)

type clientAuthDal struct {
	uniqueIdDao[model.ClientAuth]
}
