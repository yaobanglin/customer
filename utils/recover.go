package utils

import (
	"runtime/debug"

	"github.com/jander/golog/logger"
)

func RecoverListen(tag string, funs ...func()) {
	for _, f := range funs {
		f()
	}
	if recover := recover(); recover != nil {
		logger.Error(tag, recover)
		logger.Error(tag, string(debug.Stack()))
	}
}
