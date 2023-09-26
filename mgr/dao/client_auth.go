package dao

import (
	"customer/dao"
	"customer/dto"
	"customer/model"
	"time"

	"github.com/haming123/wego/worm"
)

type ClientAuthDao struct {
	dao.BaseDao[model.ClientAuth]
	dao.CreateDao[model.ClientAuth]
}

func (s *ClientAuthDao) Find(f *dto.FindDto) (count int64, models []model.ClientAuth, err error) {
	where := worm.SQLW("")
	return dao.FindWhere[model.ClientAuth](where, f.Page, f.PageSize, f.Order, model.ClientAuthTableName)
}

func (s *ClientAuthDao) Update(m *model.ClientAuth) (int64, error) {
	m.Updated = time.Now()
	return worm.Model(m).ID(m.Id).OmitALL().AddField("name", "type", "status", "update_time").Update()
}
