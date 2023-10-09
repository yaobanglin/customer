package model

import "time"

const (
	ClientAccountStatusDisable = iota
	ClientAccountStatusOffline
	ClientAccountStatusOnline
)

const (
	ClientAccountTypeUnknown = iota
	ClientAccountTypeMain
)
const (
	ClientAccountTableName = "client_accounts"
)

type ClientAccount struct {
	Id       int64     `db:"id;autoincr"`
	UniqueId string    `db:"unique_id"`
	Name     string    `db:"name"`
	ClientId int64     `db:"client_id"`
	GroupId  int64     `db:"group_id"`
	Type     int16     `db:"type"`
	Status   int16     `db:"status"`
	Created  time.Time `db:"create_time;n_update"`
	Updated  time.Time `db:"update_time"`
}

func (ent *ClientAccount) TableName() string {
	return ClientAccountTableName
}

const CustomerClientAccountTableName = "customer_client_accounts"

type CustomerClientAccount struct {
	Id         int64     `db:"id;autoincr"`
	CustomerId int64     `db:"customer_id"`
	AccountId  int64     `db:"account_id"`
	Status     int16     `db:"status"`
	Created    time.Time `db:"create_time;n_update"`
	Updated    time.Time `db:"update_time"`
}

func (ent *CustomerClientAccount) TableName() string {
	return CustomerClientAccountTableName
}
