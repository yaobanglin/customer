package utils

import (
	"strconv"
	"time"
)

const hexDigit = "0123456789abcdef"

func FormatTimeNow() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

func FormatTime(time time.Time) string {
	return time.Format("2006-01-02 15:04:05")
}

func FormatMac(mac []byte) string {
	if len(mac) == 0 {
		return ""
	}
	buf := make([]byte, 0, len(mac)*3-1)
	for i, b := range mac {
		if i > 0 {
			buf = append(buf, ':')
		}
		buf = append(buf, hexDigit[b>>4])
		buf = append(buf, hexDigit[b&0xF])
	}
	return string(buf)
}

func FormatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
