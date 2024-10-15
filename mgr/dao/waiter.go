package dao

import (
	"customer/dao"
	"customer/dto"
	"customer/model"
	"fmt"
	"time"

	"github.com/haming123/wego/worm"
)

type WaiterDao struct {
	dao.UniqueIdDao[model.Waiter]
}

func (s *WaiterDao) Find(f *dto.FindDto) (count int64, models []model.Waiter, err error) {
	where := worm.SQLW(" 1=?", 1)
	if f.Type != nil {
		where.And("type = ?", f.Type)
	}
	if f.Status != nil {
		where.And("status = ?", f.Status)
	}
	if f.StartTime != nil {
		where.And(dao.SQL_CREATE_TIME_GREATER_THAN_EQUAL, f.StartTime)
	}
	if f.EndTime != nil {
		where.And(dao.SQL_CREATE_TIME_LESS_THAN, f.EndTime)
	}
	if len(f.Keyword) > 0 {
		f.Keyword = fmt.Sprintf("%%%s%%", f.Keyword)
		where.AndExp(worm.SQLW("unique_id like ? ", f.Keyword).Or("name like ? ", f.Keyword))
	}
	return dao.FindWhere[model.Waiter](where, f.Page, f.PageSize, f.Order, model.WaiterTableName)
}

func (s *WaiterDao) Create(m *model.Waiter) (int64, error) {
	m.Updated = time.Now()
	m.Created = time.Now()
	return worm.Model(m).Insert()
}

func (s *WaiterDao) Update(m *model.Waiter) (int64, error) {
	m.Updated = time.Now()
	return worm.Model(m).ID(m.Id).OmitALL().AddField("unique_id", "name", "status", "update_time", "type").Update()
}
