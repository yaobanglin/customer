package utils

import (
	"fmt"
	"time"
)

type JsonTime time.Time

var JsonTimeFMT = "2006-01-02 15:04:05"

func (jt *JsonTime) MarshalJSON() ([]byte, error) {
	var stamp = fmt.Sprintf(`"%s"`, time.Time(*jt).Format(JsonTimeFMT))
	return []byte(stamp), nil
}

func ToJsonTime(t time.Time) *JsonTime {
	return (*JsonTime)(&t)
}

func (jt *JsonTime) UnmarshalJSON(data []byte) error {
	var err error
	t := (*time.Time)(jt)
	*t, err = time.ParseInLocation(`"`+JsonTimeFMT+`"`, string(data), time.Local)
	return err
}

func (jt *JsonTime) String() string {
	return time.Time(*jt).Format(JsonTimeFMT)
}

type JsonDate time.Time

var JsonDateFMT = "2006-01-02"

func (jt *JsonDate) MarshalJSON() ([]byte, error) {
	var stamp = fmt.Sprintf(`"%s"`, time.Time(*jt).Format(JsonDateFMT))
	return []byte(stamp), nil
}

func ToJsonDate(t time.Time) *JsonDate {
	return (*JsonDate)(&t)
}

func (jt *JsonDate) UnmarshalJSON(data []byte) error {
	var err error
	t := (*time.Time)(jt)
	*t, err = time.ParseInLocation(`"`+JsonDateFMT+`"`, string(data), time.Local)
	return err
}

func (jt *JsonDate) String() string {
	return time.Time(*jt).Format(JsonDateFMT)
}
