package timer

import (
	"customer/server/biz"
	"time"
)

func init() {
	Schedule(NewIntervalSchedule(time.Minute), biz.CacheCheckTimeout)
}
