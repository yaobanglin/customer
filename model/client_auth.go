package model

import "time"

const (
	ClientStatusDisable = iota
	ClientStatusOffline
	ClientStatusOnline
)

const (
	ClientAuthTableName = "client_auths"
)

type ClientAuth struct {
	Id       int64     `db:"id;autoincr"`
	UniqueId string    `db:"unique_id"`
	Name     string    `db:"name"`
	Type     int16     `db:"type"`
	Status   int16     `db:"status"`
	Created  time.Time `db:"create_time;n_update"`
	Updated  time.Time `db:"update_time"`
}

func (ent *ClientAuth) TableName() string {
	return ClientAuthTableName
}
