package biz

import (
	"customer/utils"
)

// var gWaitersCache = NewBizCache[int64, *model.Waiter]()
// var gWaiterIdsCache = NewBizCache[string, int64]()
// var gClientsCache = NewBizCache[string, *model.ClientAuth]()

// var gCustomerIdsCache = NewBizCache[string, int64]()
// var gCustomersCache = NewBizCache[int64, *model.Customer]()
var DefaultCacheTimeout = utils.EnvInt32("DEFAULT_CACHE_SEC", 24*60*60)
var BadCacheTimeout = utils.EnvInt32("BAD_CACHE_SEC", 30*60)

func CacheCheckTimeout() {
	// gWaitersCache.CheckTimeout()
	// gWaiterIdsCache.CheckTimeout()
	// gClientsCache.CheckTimeout()
	// gCustomerIdsCache.CheckTimeout()
	// gCustomersCache.CheckTimeout()
}
