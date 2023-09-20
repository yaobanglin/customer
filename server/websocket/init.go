package websocket

import (
	"customer/server/biz"
	"customer/server/websocket/handler"

	"github.com/panjf2000/ants"
)

var gClientMgr = newClientMgr()
var routine_pool, _ = ants.NewPool(20)

func init() {
	handler.SetPushClientMsg(gClientMgr.PushMsg)
	biz.SetPushClientMsg(gClientMgr.PushMsg)
	gClientMgr.Start()
}

func PushClientMsg(accountId int64, msg interface{}) {
	gClientMgr.PushMsg(accountId, msg)
}

func ClientMsgClear(lastDay int) {
	gClientMgr.msgClear(lastDay)
}
