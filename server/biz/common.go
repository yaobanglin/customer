package biz

import (
	"customer/cache"
	"customer/server/dao"
	"customer/sync"
	"customer/utils"
	"fmt"
)

var gPushClientMsg func(int64, interface{})

func SetPushClientMsg(f func(int64, interface{})) {
	gPushClientMsg = f
}

func GetKeyLock() sync.IKeyLock {
	return dao.GetKeyLock()
}

type FindById[T any] interface {
	FindById(int64) *T
}

type FindByUniqueId[T any] interface {
	FindById[T]
	FindByUniqueId(string) *T
}

func cacheModelFindById[T any](id int64, modelKey string, find FindById[T]) (m *T) {
	if id == 0 {
		return
	}
	key := cache.GenerateKey(modelKey, id)
	m, _ = cache.Get(key, func() (*T, int32) {
		m = find.FindById(id)
		return m, DefaultCacheTimeout
	})
	return
}

func cacheModelFindByUniqueId[T any](uniqueId, modelKey string, find FindByUniqueId[T], fid func(*T) int64) (m *T) {
	if len(uniqueId) == 0 {
		return nil
	}
	key := cache.GenerateKey(modelKey, uniqueId)
	id := cache.GetInt64(key, -1)
	if id == -1 {
		m = find.FindByUniqueId(uniqueId)
		if m != nil {
			id = fid(m)
			cache.Set(key, id, DefaultCacheTimeout)
			cache.Set(cache.GenerateKey(modelKey, id), m, DefaultCacheTimeout)
		} else {
			cache.Set(key, 0, BadCacheTimeout)
		}
		return
	}
	return cacheModelFindById[T](id, modelKey, find)
}

func RobotOutTime() string {
	return fmt.Sprintf("⏰%s⏰", utils.FormatTimeNow())
}
