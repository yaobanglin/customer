package sync

type IKeyLock interface {
	Lock(key interface{})
	Unlock(key interface{})
	TryLock(key interface{}) bool
}
