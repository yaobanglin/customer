package model

import "time"

const SalesCardTableName = "sales_cards"

type SalesCard struct {
	Id              int64     `db:"id;autoincr"`
	CustomerId      int64     `db:"customer_id"`
	CreateId        int64     `db:"create_id"`
	ClientAccountId int64     `db:"client_account_id"`
	CardNo          string    `db:"card_no"`
	ConfirmNo       string    `db:"confirm_no"`
	Product         string    `db:"product"`
	Price           string    `db:"price"`
	Created         time.Time `db:"create_time;n_update"`
	Updated         time.Time `db:"update_time"`
}

func (ent *SalesCard) TableName() string {
	return SalesCardTableName
}
