package handler

import (
	"customer/message"
	"customer/server/biz"
	"fmt"
	"strings"

	"github.com/jander/golog/logger"
)

type selfInfo struct {
	Name     string `json:"name"`
	Alias    string `json:"alias"`
	UniqueId string `json:"wxid"`
}

func (self *selfInfo) String() string {
	return fmt.Sprintf("wxid: %s alias: %s name: %s", self.UniqueId, self.Alias, self.Name)
}
func selfinfoHandler(accountId int64, data *selfInfo) error {
	logger.Info("selfInfo", data)
	m := biz.ClientAccountFindByUniqueId(data.UniqueId)
	if m == nil || !strings.EqualFold(m.Name, data.Name) {
		biz.ClientAccountUpName(data.UniqueId, data.Name)
	}
	return nil
}
func init() {
	gHandlers[message.SelfInfoType] = &jsonHandler[selfInfo]{
		next: selfinfoHandler,
	}
}
