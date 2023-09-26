package dao

import (
	"github.com/haming123/wego/worm"
)

type BaseDao[T any] struct {
}

func (this *BaseDao[T]) FindById(id int64) *T {
	var m T
	ok, err := worm.Model(&m).ID(id).Get()
	if err == nil && ok {
		return &m
	}
	return nil
}

func (this *BaseDao[T]) Delete(id int64) (int64, error) {
	var m T
	return worm.Model(&m).ID(id).Delete()
}

type CreateDao[T any] struct {
}

func (this *CreateDao[T]) Create(m *T) (int64, error) {
	return worm.Model(m).Insert()
}

func (dao *CreateDao[T]) CreateTx(tx *worm.DbSession, m *T) (int64, error) {
	return tx.Model(m).Insert()
}

type UniqueIdDao[T any] struct {
	BaseDao[T]
}

func (this *UniqueIdDao[T]) FindByUniqueId(uniqueId string) *T {
	var m T
	ok, err := worm.Model(&m).Where("unique_id = ?", uniqueId).Get()
	if err == nil && ok {
		return &m
	}
	return nil
}
