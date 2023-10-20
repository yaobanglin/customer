package model

import "time"

const (
	PaymentWait = int16(iota + 1)
	PaymentReceiving
	PaymentComplete
	PaymentCancel
)
const PaymentTableName = "payments"

type Payment struct {
	CustomerId      int64     `db:"customer_id"`
	CreateId        int64     `db:"create_id"`
	Id              int64     `db:"id;autoincr"`
	ClientAccountId int64     `db:"client_account_id"`
	OrderNo         string    `db:"order_no"`
	Status          int16     `db:"status"`
	BankInfo        string    `db:"bank_info"`
	PayAmount       float64   `db:"pay_amount"`
	BeforeAmount    float64   `db:"before_amount"`
	Finance         string    `db:"finance"`
	Voucher         string    `db:"voucher"`
	Note            string    `db:"note"`
	Created         time.Time `db:"create_time;n_update"`
	Updated         time.Time `db:"update_time"`
}

func (ent *Payment) TableName() string {
	return PaymentTableName
}
