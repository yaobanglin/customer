package utils

import (
	"os"
	"strconv"
	"strings"
)

func EnvString(envName, def string) string {
	value := os.Getenv(envName)
	if len(strings.TrimSpace(value)) > 0 {
		return value
	}
	return def
}

func EnvStrings(envName, def, sep string) []string {
	return strings.Split(EnvString(envName, def), sep)
}

func EnvValue[T any](envName string, def T, fun func(value string) (T, error)) T {
	value := EnvString(envName, "")
	if len(value) > 0 {
		v, err := fun(value)
		if err == nil {
			return v
		}
	}
	return def
}

func EnvInt(envName string, def int) int {
	return EnvValue(envName, def, func(value string) (int, error) {
		return strconv.Atoi(value)
	})
}
func EnvInt32(envName string, def int32) int32 {
	return EnvValue(envName, def, func(value string) (int32, error) {
		v, err := strconv.Atoi(value)
		return int32(v), err
	})
}

func EnvInt64(envName string, def int64) int64 {
	return EnvValue(envName, def, func(value string) (int64, error) {
		return strconv.ParseInt(value, 10, 64)
	})
}

func EnvUInt64(envName string, def uint64) uint64 {
	return EnvValue(envName, def, func(value string) (uint64, error) {
		return strconv.ParseUint(value, 10, 64)
	})
}

func EnvFloat32(envName string, def float32) float32 {
	return EnvValue(envName, def, func(value string) (float32, error) {
		v, err := strconv.ParseFloat(value, 32)
		return float32(v), err
	})
}

func EnvFloat64(envName string, def float64) float64 {
	return EnvValue(envName, def, func(value string) (float64, error) {
		return strconv.ParseFloat(value, 64)
	})
}

func EnvBool(envName string, def bool) bool {
	return EnvValue(envName, def, func(value string) (bool, error) {
		return strconv.ParseBool(value)
	})
}

func DefaultStr(v string, def string) string {
	if len(strings.TrimSpace(v)) == 0 {
		return def
	}
	return v
}
