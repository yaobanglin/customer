package sync

import (
	"sync"
	"sync/atomic"
)

var mutexPool = sync.Pool{
	New: func() interface{} {
		return &sync.Mutex{}
	},
}

type LockObj struct {
	Lock *sync.Mutex
	Num  int32
}

type LocalKeyLock struct {
	globalLock sync.Mutex
	locks      map[interface{}]*LockObj
}

func NewLocalKeyLock() *LocalKeyLock {
	return &LocalKeyLock{
		locks: make(map[interface{}]*LockObj),
	}
}

func (l *LocalKeyLock) getLock(key interface{}) *sync.Mutex {

	l.globalLock.Lock()
	defer l.globalLock.Unlock()

	if lockObj, ok := l.locks[key]; ok {
		atomic.AddInt32(&lockObj.Num, 1)
		return lockObj.Lock
	}
	lock := mutexPool.Get().(*sync.Mutex)
	l.locks[key] = &LockObj{
		Lock: lock,
		Num:  1,
	}
	return lock
}

func (l *LocalKeyLock) Lock(key interface{}) {
	l.getLock(key).Lock()
}

func (l *LocalKeyLock) TryLock(key interface{}) bool {
	return l.getLock(key).TryLock()
}

func (l *LocalKeyLock) Unlock(key interface{}) {
	l.globalLock.Lock()
	defer l.globalLock.Unlock()

	l.locks[key].Lock.Unlock()
	atomic.AddInt32(&l.locks[key].Num, -1)
	//clean
	for _, v := range l.locks {
		if v.Num <= 0 {
			mutexPool.Put(l.locks[key].Lock)
			delete(l.locks, key)
		}
	}
}
