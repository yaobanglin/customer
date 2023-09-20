package timer

import (
	"customer/server/biz"
	"customer/server/websocket"
	"customer/utils"
	"strings"

	"github.com/jander/golog/logger"
)

func init() {
	specs := strings.Split(utils.EnvString("SETTLED_CRONS", "0 0 10,22 * * ?"), "|")
	for _, spec := range specs {
		if len(spec) == 0 {
			continue
		}
		logger.Info("timer->add", spec)
		AddFunc(spec, func() {
			biz.SalesOrderSettlementAll()
		})
	}
	AddFunc("0 0 21 * * ?", func() {
		websocket.ClientMsgClear(utils.EnvInt("MSG_LAST_DAY", 15))
	})
}
