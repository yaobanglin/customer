package timer

import (
	"fmt"
	"time"

	"github.com/robfig/cron"
)

var g_cron = cron.New()

func init() {
	go g_cron.Start()
}

type IntervalSchedule struct {
	Interval func() time.Duration
}

func DefaultInterval(d time.Duration) func() time.Duration {
	return func() time.Duration {
		return d
	}
}

func NewIntervalSchedule(d time.Duration) *IntervalSchedule {
	return &IntervalSchedule{
		Interval: DefaultInterval(d),
	}
}

func (c *IntervalSchedule) Next(t time.Time) time.Time {
	if c.Interval == nil {
		panic("Interval == nil")
	}
	d := c.Interval()
	if d <= 0 {
		panic(fmt.Sprintf("Interval return %d", d))
	}
	return t.Add(d)
}

type Schedule1 cron.Schedule

func AddFunc(spec string, fun func()) error {
	return g_cron.AddFunc(spec, fun)
}
func Schedule(schedule cron.Schedule, fun func()) {
	g_cron.Schedule(schedule, cron.FuncJob(fun))
}
