package utils

import (
	"os"
	"path/filepath"
)

func EnsureDirExist(path string) {
	dir := filepath.Dir(path)
	if !PathExist(dir) {
		os.MkdirAll(dir, os.ModePerm)
	}
}

func PathExist(path string) bool {
	if _, err := os.Stat(path); err != nil {
		return false
	}
	return true
}
