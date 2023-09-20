package main

import (
	"customer/mgr/api"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jander/golog/logger"
)

func main() {
	logger.Console.SetOutput(os.Stdout)
	r := gin.Default()
	api.Init(&r.RouterGroup)
	r.Run(":80")
}
