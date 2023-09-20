package biz

import (
	"math/rand"
	"sync"
	"time"

	"github.com/jander/golog/logger"
)

type cacheItem[T any] struct {
	current T
	expire  *time.Time
}

func (v *cacheItem[T]) hasExpire() bool {
	return v.expire != nil && v.expire.Before(time.Now())
}

func NewCacheItem[T any](v T, timeout time.Duration) *cacheItem[T] {
	item := &cacheItem[T]{
		current: v,
	}
	if timeout != -1 {
		expireTime := time.Now().Add(timeout + time.Millisecond*time.Duration(rand.Intn(30000)))
		item.expire = &expireTime
	}
	return item
}

type bizCache[K comparable, V any] struct {
	caches map[K]*cacheItem[V]
	mutex  *sync.RWMutex
}

func NewBizCache[K comparable, V any]() *bizCache[K, V] {
	return &bizCache[K, V]{
		caches: map[K]*cacheItem[V]{},
		mutex:  &sync.RWMutex{},
	}
}

func (c *bizCache[K, V]) Put(k K, v V, timeout time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.caches[k] = NewCacheItem[V](v, timeout)
}

func (c *bizCache[K, V]) Remove(k K) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	delete(c.caches, k)
}

func (c *bizCache[K, V]) Get(k K) (v V, ok bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	item := c.caches[k]
	ok = false
	if item != nil && !item.hasExpire() {
		v = item.current
		ok = true
	}
	return
}
func (c *bizCache[K, V]) CheckTimeout() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	for k, v := range c.caches {
		if v.hasExpire() {
			logger.Debug("expire", v.expire.Unix(), k, v.current)
			delete(c.caches, k)
		}
	}
}

func (c *bizCache[K, V]) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	for k := range c.caches {
		delete(c.caches, k)
	}
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
