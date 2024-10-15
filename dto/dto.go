package dto

import (
	"time"
)

type PaymentConfirmDto struct {
	Id        string
	PayAmount float64
	Finance   string
	Voucher   string
	Note      string
}

type FindDto struct {
	CustomerIds []int64
	Status      *int16
	StartTime   *time.Time
	EndTime     *time.Time
	Page        int64
	PageSize    int64
	Keyword     string
	Keyword1    string
	Type        *int16
	Order       string
	Group       string
	Language    string
}

type WaiterCreateOrUpDto struct {
	Id       string
	UniqueId string
	Name     string
	Status   int16
	Type     int16
}

type ClientAccountCreateOrDto struct {
	Id       string
	Name     string
	UniqueId string
	GroupId  int64
	Status   int16
	Type     int16
	ClientId int64
}

type ClientAuthCreateOrDto struct {
	Id       string
	Name     string
	UniqueId string
	Status   int16
	Type     int16
}
