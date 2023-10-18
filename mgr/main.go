package main

import (
	"customer/mgr/api"
	"customer/mgr/biz"
	"customer/timer"
	"customer/utils"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jander/golog/logger"
)

func main() {
	logger.Console.SetOutput(os.Stdout)
	r := gin.Default()
	api.Init(&r.RouterGroup)
	timer.AddFunc(utils.EnvString("AMOUNT_SNAPSHOT_CRONS", "0 0 10 * * ?"), func() {
		err := biz.CustomerCreateAmountSnapshot()
		if err != nil {
			logger.Error("AmountSnapshot", err)
		}
	})
	r.Run(":80")
}
