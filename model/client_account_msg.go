package model

import "time"

type ClientAccountMsg struct {
	Id            int64     `db:"id;autoincr"`
	MsgId         int64     `db:"msg_id"`
	MsgTime       int       `db:"msg_time"`
	ClientAccount string    `db:"client_account"`
	Receive       string    `db:"receive"`
	Sender        string    `db:"sender"`
	Content       string    `db:"content"`
	Created       time.Time `db:"create_time;n_update"`
}

func (ent *ClientAccountMsg) TableName() string {
	return "client_account_msgs"
}
