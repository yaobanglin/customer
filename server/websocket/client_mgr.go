package websocket

import (
	"customer/message"
	"customer/server/biz"
	"customer/transfer"
	"customer/utils"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/jander/golog/logger"
)

type ClientMgr struct {
	clients map[int64]*client
	Mutex   *sync.Mutex
}

func newClientMgr() *ClientMgr {
	mgr := &ClientMgr{
		clients: make(map[int64]*client),
		Mutex:   &sync.Mutex{},
	}
	return mgr
}

func (mgr *ClientMgr) Put(c *client) {
	if c.token == nil || !c.hasInit() {
		return
	}
	mgr.Mutex.Lock()
	defer mgr.Mutex.Unlock()
	mgr.clients[c.accountId] = c
}

func (mgr *ClientMgr) Remove(c *client) bool {
	if c.token == nil || !c.hasInit() {
		return false
	}
	mgr.Mutex.Lock()
	defer mgr.Mutex.Unlock()
	it, ok := mgr.clients[c.accountId]
	if ok && it == c {
		delete(mgr.clients, c.accountId)
		return true
	}
	return false
}

func (mgr *ClientMgr) Start() {
	routine_pool.Submit(func() {
		transfer.SubscribeClientMsg(mgr.onAccept)
	})
	routine_pool.Submit(func() {
		transfer.SubscribeClientMsg(mgr.onAccept)
	})
}

func (mgr *ClientMgr) findByCustomerClientAccountIds(uniqueId string) (ids []int64, err error) {
	customer := biz.CustomerFindByUniqueId(uniqueId)
	if customer == nil {
		return
	}
	return biz.CustomerFindAccountIdsByCustomerId(customer.Id)
}

func (mgr *ClientMgr) msgClear(lastDay int) {
	mgr.Mutex.Lock()
	defer mgr.Mutex.Unlock()
	if lastDay > 0 {
		lastDay = -lastDay
	}
	sql := fmt.Sprintf(`{"sql":"DELETE FROM MSG WHERE CreateTime < %d"}`, time.Now().AddDate(0, 0, lastDay).Unix())
	for _, it := range mgr.clients {
		bytes, _ := message.BuilderWebSocketPacket(message.MsgClearType, []byte(sql))
		it.SendMsg(bytes)
	}
}

func (mgr *ClientMgr) sendClientMsg(accountId int64, msg *transfer.ClientMsg) bool {
	c := mgr.clients[accountId]
	if c != nil && c.SendMsg(msg.Data) {
		return true
	}
	return false
}

func (mgr *ClientMgr) onAccept(msg *transfer.ClientMsg) {
	defer utils.RecoverListen("onAccept")
	mgr.Mutex.Lock()
	defer mgr.Mutex.Unlock()

	idx := rand.Intn(len(msg.AccountIds))
	if mgr.sendClientMsg(msg.AccountIds[idx], msg) {
		return
	}

	for _, id := range msg.AccountIds {
		if mgr.sendClientMsg(id, msg) {
			return
		}
	}

	time.Sleep(time.Second)
	logger.Warn("ClientMgr->PublishClientEventMsg", msg)
	transfer.PublishClientMsg(msg)
}
