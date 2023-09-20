package model

import (
	"fmt"
	"time"
)

const (
	WaiterStatusOff = iota
	WaiterStatusOn
)

const (
	WaiterTypeDefault = iota
	WaiterTypesMgr
)

const WaiterTableName = "waiters"

type Waiter struct {
	Id       int64     `db:"id;autoincr"`
	UniqueId string    `db:"unique_id"`
	Name     string    `db:"name"`
	Status   int16     `db:"status"`
	Type     int16     `db:"type"`
	Created  time.Time `db:"create_time;n_update"`
	Updated  time.Time `db:"update_time"`
}

func (w *Waiter) TableName() string {
	return "waiters"
}
func (w *Waiter) String() string {
	return fmt.Sprintf("Waiter=>Id: %v UniqueId:%s Name: %s Type: %d Status: %d", w.Id, w.UniqueId, w.Name, w.Type, w.Status)
}
