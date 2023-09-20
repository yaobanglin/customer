package dao

import (
	"customer/model"
	"time"

	"github.com/haming123/wego/worm"
)

type clientAccountDal struct {
	uniqueIdDao[model.ClientAccount]
}

func (s *clientAccountDal) Online(id int64) (int64, error) {
	m := &model.ClientAccount{
		Status:  model.ClientAccountStatusOnline,
		Updated: time.Now(),
	}
	return worm.Model(m).ID(id).OmitALL().AddField("status", "update_time").Update()
}

func (s *clientAccountDal) Offline(id int64) (int64, error) {
	m := &model.ClientAccount{
		Status:  model.ClientAccountStatusOffline,
		Updated: time.Now(),
	}
	return worm.Model(m).ID(id).OmitALL().AddField("status", "update_time").Update()
}

func (s *clientAccountDal) UpName(uniqueId, name string) (int64, error) {
	result, err := worm.SQL("update client_accounts set name = ? , update_time= ?  where unique_id = ?",
		name, time.Now(), uniqueId).Exec()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
