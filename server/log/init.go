package log

import (
	"os"

	"github.com/jander/golog/logger"
)

func init() {
	logger.Console.SetOutput(os.Stdout)
}
