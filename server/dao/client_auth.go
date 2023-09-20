package dao

import (
	"customer/model"

	"github.com/haming123/wego/worm"
)

type clientAuthDal struct {
	BaseDao[model.ClientAuth]
}

func (s *clientAuthDal) FindByUniqueId(uniqueId string) *model.ClientAuth {
	rebot := &model.ClientAuth{}
	ok, err := worm.Model(rebot).Where("unique_id = ?", uniqueId).Get()
	if err == nil && ok {
		return rebot
	}
	return nil
}
