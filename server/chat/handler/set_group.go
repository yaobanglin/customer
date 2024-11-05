package handler

import (
	"customer/message"
	"customer/model"
	"customer/server/biz"
	"customer/transfer"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jander/golog/logger"
)

type setHandle struct {
}

func (h *setHandle) Analysis(instruct string) ([]string, error) {
	// reg := regexp.MustCompile(`^/setgroup\s+(([0-4]{1})|([0-4]{1})\s+([0-9]+))$`)
	reg := regexp.MustCompile(`^/setgroup\s+([0-4]{1})(\D*|\s+[0-9]+)$`)
	instruct = strings.TrimSpace(instruct)
	result := reg.FindAllStringSubmatch(instruct, -1)
	if len(result) == 0 || len(result[0]) < 3 {
		return nil, errors.New("")
	}
	return result[0][1:], nil
}

func (h *setHandle) getCustomerName(data *ChatData) {
	time.Sleep(2 * time.Second)
	sendData := map[string]string{
		"wxid": data.From,
	}
	transfer.PublishClientMsg(transfer.NewClientMsg([]int64{data.AccountId}, message.FindFriendType, sendData))
}

func (h *setHandle) setCustomerInfo(data *ChatData, _type int, group string) (err error) {
	biz.GetKeyLock().Lock(data.From)
	defer biz.GetKeyLock().Unlock(data.From)
	if data.Customer == nil {
		_, err = biz.CustomerCreate(&model.Customer{
			Name:            "unknown",
			UniqueId:        data.From,
			Status:          model.CustomerStatusOn,
			Type:            int16(_type),
			Group:           group,
			ClientAccountId: data.AccountId,
		}, 0)
	} else {
		err = biz.CustomerUpdate(&model.Customer{
			Id:              data.Customer.Id,
			Status:          model.CustomerStatusOn,
			Type:            int16(_type),
			ClientAccountId: data.AccountId,
			Group:           group,
		})
	}
	go h.getCustomerName(data)
	return
}
func (h *setHandle) Handle(data *ChatData) string {
	_type, err := strconv.Atoi(data.Args[0])
	if err != nil {
		logger.Error("set ", data.Args, err)
		return ""
	}
	group := data.Args[1]
	if len(group) == 0 {
		group = data.Args[0]
	}
	switch _type {
	case 0:
		if data.Customer == nil {
			err = errors.New("Customer nill")
		} else {
			err = biz.CustomerUpStatus(0, data.Customer.Id)
		}
	case 1, 2, 3:
		err = h.setCustomerInfo(data, _type, strings.TrimSpace(group))
	default:
	}
	if err == nil {
		return fmt.Sprintf(`[得意]setgroup %d %s成功[得意]
[%s]`, _type, group, biz.RobotOutTime())
	} else {
		logger.Error("setgroup ", _type, err)
	}
	return ""
}

func (h *setHandle) Authority(data *ChatData) bool {
	if data.Waiter == nil ||
		data.Waiter.Status == model.WaiterStatusOff {
		return false
	}
	if len(data.Args) == 0 || (data.Args[0] != "0" && data.Waiter.Type != model.WaiterTypesMgr) {
		return false
	}
	return true
}

func (h *setHandle) Describe() string {
	return "/setgroup 0|1 xxx|2 xxx 0:关闭 1:买家 2:卖家 xxx为分组名"
}

func init() {
	registerHandle("/setgroup", &setHandle{})
}
