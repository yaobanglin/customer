package model

import "time"

const (
	ClientAccountGroupTableName = "client_account_groups"
)

type ClientAccountGroup struct {
	Id      int64     `db:"id;autoincr"`
	Name    string    `db:"name"`
	Created time.Time `db:"create_time;n_update"`
	Updated time.Time `db:"update_time"`
}

func (ent *ClientAccountGroup) TableName() string {
	return ClientAccountGroupTableName
}
