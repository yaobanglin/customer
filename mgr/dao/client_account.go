package dao

import (
	"customer/dao"
	"customer/dto"
	"customer/model"
	"time"

	"github.com/haming123/wego/worm"
)

type ClientAccountDao struct {
	dao.CreateDao[model.ClientAccount]
}

func (s *ClientAccountDao) Find(f *dto.FindDto) (count int64, models []model.ClientAccount, err error) {
	where := worm.SQLW("")
	return dao.FindWhere[model.ClientAccount](where, f.Page, f.PageSize, f.Order, model.ClientAccountTableName)
}

func (s *ClientAccountDao) Update(m *model.ClientAccount) (int64, error) {
	m.Updated = time.Now()
	return worm.Model(m).ID(m.Id).OmitALL().AddField("name", "type", "status", "update_time", "client_id", "group_id").Update()
}
