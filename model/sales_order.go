package model

import "time"

const (
	SalesOrderNotSettled = int16(iota + 1)
	SalesOrderCancel
	SalesOrderSettled
)

const SalesOrderTableName = "sales_orders"

type SalesOrder struct {
	Id              int64     `db:"id;autoincr"`
	CustomerId      int64     `db:"customer_id"`
	CreateId        int64     `db:"create_id"`
	ClientAccountId int64     `db:"client_account_id"`
	OrderNo         string    `db:"order_no"`
	ConfirmNo       string    `db:"confirm_no"`
	Product         string    `db:"product"`
	Price           float64   `db:"price"`
	Num             int64     `db:"num"`
	Amount          float64   `db:"amount"`
	Status          int16     `db:"status"`
	Created         time.Time `db:"create_time;n_update"`
	Updated         time.Time `db:"update_time"`
}

func (ent *SalesOrder) TableName() string {
	return SalesOrderTableName
}
