package websocket

import (
	"github.com/panjf2000/ants"
)

var gClientMgr = newClientMgr()
var routine_pool, _ = ants.NewPool(10)

func init() {
	gClientMgr.Start()
}

func ClientMsgClear(lastDay int) {
	gClientMgr.msgClear(lastDay)
}
