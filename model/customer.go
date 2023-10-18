package model

import (
	"fmt"
	"time"
)

const (
	CustomerStatusOff = int16(iota)
	CustomerStatusOn
)

const (
	CustomerTypeBuy = int16(iota + 1)
	CustomerTypeSell
	CustomerMgr
)
const CustomerTableName = "customers"

type Customer struct {
	Id              int64     `db:"id;autoincr"`
	ClientAccountId int64     `db:"client_account_id"`
	UniqueId        string    `db:"unique_id"`
	Name            string    `db:"name"`
	Type            int16     `db:"type"`
	Group           string    `db:"group_id"`
	Status          int16     `db:"status"`
	Created         time.Time `db:"create_time;n_update"`
	Updated         time.Time `db:"update_time"`
}

func (c *Customer) String() string {
	return fmt.Sprintf("Customer=>Id: %v UniqueId:%s Name: %s Type: %d Status: %d", c.Id, c.UniqueId, c.Name, c.Type, c.Status)
}

func (c *Customer) TableName() string {
	return CustomerTableName
}

func (c *Customer) TypeStr() string {
	switch c.Type {
	case 0:
		return "Close"
	case 1:
		return "Buyer"
	case 2:
		return "Seller"
	case 3:
		return "Manage"
	}
	return ""
}

const CustomerAmountTableName = "customer_amounts"

type Customer1 struct {
	Id       int64     `db:"id;autoincr"`
	UniqueId string    `db:"unique_id"`
	Name     string    `db:"name"`
	Type     int16     `db:"type"`
	Group    string    `db:"group_id"`
	Status   int16     `db:"status"`
	Created  time.Time `db:"create_time;n_update"`
	Updated  time.Time `db:"update_time"`
	Amount   float64   `db:"amount"`
}

func (w *Customer1) String() string {
	return fmt.Sprintf("Customer1=>Id: %v UniqueId:%s Name: %s Type: %d", w.Id, w.UniqueId, w.Name, w.Type)
}
func (c *Customer1) TypeStr() string {
	switch c.Type {
	case 0:
		return "Close"
	case 1:
		return "Buyer"
	case 2:
		return "Seller"
	case 3:
		return "Manage"
	}
	return ""
}

type CustomerAmount struct {
	Id      int64     `db:"id"`
	Amount  float64   `db:"amount"`
	Created time.Time `db:"create_time;n_update"`
	Updated time.Time `db:"update_time"`
}

func (ent *CustomerAmount) TableName() string {
	return "customer_amounts"
}

type CustomerAmountSnapshot struct {
	Id         int64     `db:"id"`
	CustomerId int64     `db:"customer_id"`
	Amount     float64   `db:"amount"`
	Created    time.Time `db:"create_time;n_update"`
	Updated    time.Time `db:"update_time"`
}

func (ent *CustomerAmountSnapshot) TableName() string {
	return "customer_amount_snapshots"
}
