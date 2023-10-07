package websocket

import (
	"customer/message"
	"customer/queue"
	"customer/server/biz"
	"customer/utils"
	"fmt"
	"sync"
	"time"

	"github.com/jander/golog/logger"
)

type ClientMgr struct {
	clients map[int64]*client
	Mutex   *sync.Mutex
	// msgs    chan *sendMsg
}

// type sendMsg struct {
// 	accountId int64
// 	msg       interface{}
// }

func newClientMgr() *ClientMgr {
	mgr := &ClientMgr{
		clients: make(map[int64]*client),
		Mutex:   &sync.Mutex{},
		// msgs:    make(chan *sendMsg, 200),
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

func (mgr *ClientMgr) Remove(c *client) {
	if c.token == nil || !c.hasInit() {
		return
	}
	mgr.Mutex.Lock()
	defer mgr.Mutex.Unlock()
	it, ok := mgr.clients[c.accountId]
	if ok && it == c {
		delete(mgr.clients, c.accountId)
	}
}

// func (mgr *ClientMgr) PushMsg(accountId int64, msg interface{}) {
// 	if msg == nil {
// 		return
// 	}
// 	mgr.msgs <- &sendMsg{
// 		accountId: accountId,
// 		msg:       msg,
// 	}
// 	logger.Debug(len(mgr.msgs), accountId, msg)
// }

func (mgr *ClientMgr) Start() {
	// routine_pool.Submit(mgr.work)
	// routine_pool.Submit(mgr.work)
	routine_pool.Submit(func() {
		queue.SubscribeClientMsg(mgr.onAccept)
	})
	routine_pool.Submit(func() {
		queue.SubscribeClientMsg(mgr.onAccept)
	})
}

// func (mgr *ClientMgr) work() {
// 	var msg *sendMsg
// 	for {
// 		if msg = <-mgr.msgs; msg != nil {
// 			switch msg.msg.(type) {
// 			case []byte:
// 				mgr.push(msg)
// 			case *message.SendChatMessage:
// 				mgr.pushChat(msg)
// 			}
// 			time.Sleep(time.Second / 4)
// 		}
// 	}
// }

func (mgr *ClientMgr) findByCustomerClientAccountIds(uniqueId string) (ids []int64, err error) {
	customer := biz.CustomerFindByUniqueId(uniqueId)
	if customer == nil {
		return
	}
	return biz.CustomerFindAccountIdsByCustomerId(customer.Id)
}

// func (mgr *ClientMgr) pushChat(msg *sendMsg) {
// 	defer utils.RecoverListen("pushChat")
// 	if msg.accountId == 0 {
// 		mgr.Mutex.Lock()
// 		chatMsg := msg.msg.(*message.SendChatMessage)
// 		ids, err := mgr.findByCustomerClientAccountIds(chatMsg.From)
// 		if err != nil || len(ids) == 0 {
// 			mgr.Mutex.Unlock()
// 			return
// 		}
// 		for _, id := range ids {
// 			c, ok := mgr.clients[id]
// 			if ok {
// 				msg.accountId = c.accountId
// 				mgr.Mutex.Unlock()
// 				mgr.pushChat(msg)
// 				return
// 			}
// 		}
// 		mgr.Mutex.Unlock()
// 		time.Sleep(time.Second)
// 		mgr.msgs <- msg
// 		return
// 	}
// 	bytes, err := message.BuilderWebSocketPacket(message.ChatType, msg.msg)
// 	if err != nil {
// 		return
// 	}
// 	msg.msg = bytes
// 	mgr.push(msg)
// }

//	func (mgr *ClientMgr) push(msg *sendMsg) {
//		defer utils.RecoverListen("push")
//		mgr.Mutex.Lock()
//		defer mgr.Mutex.Unlock()
//		c := mgr.clients[msg.accountId]
//		if c != nil {
//			c.SendMsg(msg.msg)
//		} else {
//			time.Sleep(time.Second)
//			mgr.msgs <- msg
//		}
//	}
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

func (mgr *ClientMgr) onAccept(msg *queue.EventMsg) {
	defer utils.RecoverListen("onAccept")
	mgr.Mutex.Lock()
	defer mgr.Mutex.Unlock()
	for _, id := range msg.AccountIds {
		if id == 0 {
			logger.Warn("ClientMgr->PublishClientEventMsg", msg)
			return
		}
		c := mgr.clients[id]
		if c != nil {
			c.SendMsg(msg.Data)
			return
		}
	}
	time.Sleep(time.Second)
	logger.Warn("ClientMgr->PublishClientEventMsg", msg)
	queue.PublishClientEventMsg(msg)
}
