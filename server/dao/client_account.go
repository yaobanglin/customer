package dao

import (
	"customer/dao"
	"customer/model"
	"time"

	"github.com/haming123/wego/worm"
)

type clientAccountDao struct {
	dao.UniqueIdDao[model.ClientAccount]
}

func (s *clientAccountDao) Online(id int64) (int64, error) {
	m := &model.ClientAccount{
		Status:  model.ClientAccountStatusOnline,
		Updated: time.Now(),
	}
	return worm.Model(m).ID(id).OmitALL().AddField("status", "update_time").Update()
}

func (s *clientAccountDao) Offline(id int64) (int64, error) {
	m := &model.ClientAccount{
		Status:  model.ClientAccountStatusOffline,
		Updated: time.Now(),
	}
	return worm.Model(m).ID(id).OmitALL().AddField("status", "update_time").Update()
}

func (s *clientAccountDao) UpName(uniqueId, name string) (int64, error) {
	result, err := worm.SQL("update client_accounts set name = ? , update_time= ?  where unique_id = ?",
		name, time.Now(), uniqueId).Exec()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *clientAccountDao) FindGroupAccountIdsByGroupId(groupId int64) (ids []int64, err error) {
	return worm.Table(model.ClientAccountTableName).
		Select("id").
		And("group_id = ?", groupId).
		And("status != ?", model.ClientAccountStatusDisable).
		OrderBy("type desc").
		FindInt()
}
