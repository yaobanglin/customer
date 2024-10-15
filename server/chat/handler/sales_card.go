package handler

import (
	"customer/model"
	"customer/server/biz"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jander/golog/logger"
)

var SALES_CARD_REGEXP = `([a-zA-Z0-9][a-zA-Z0-9\s\-\\n]{10,})\s+([\d]+\.*[\d]*[A-Z\-a-z]+)\s+#([0-9a-zA-Z]{6})`

type salesCard struct {
	kefuHandle
}

func (h *salesCard) Analysis(instruct string) ([]string, error) {
	instruct = strings.TrimSpace(instruct)
	reg := regexp.MustCompile(SALES_CARD_REGEXP)
	result := reg.FindAllStringSubmatch(instruct, -1)
	if len(result) == 0 {
		return nil, errors.New("")
	}
	return []string{instruct}, nil
}

func (h *salesCard) Handle(data *ChatData) string {
	reg := regexp.MustCompile(SALES_CARD_REGEXP)
	result := reg.FindAllStringSubmatch(data.Args[0], -1)
	for _, it := range result {
		_, err := biz.SalesCardCreate(&model.SalesCard{
			CustomerId:      data.Customer.Id,
			CreateId:        data.Waiter.Id,
			CardNo:          fmt.Sprintf("%d", data.Id),
			ConfirmNo:       it[3],
			Price:           it[2],
			Product:         it[1],
			ClientAccountId: data.AccountId,
		})
		if err != nil {
			logger.Error("SalesCardCreate", data.Args, err)
		}
	}
	return ""
}

func (h *salesCard) Describe() string {
	return ""
}

func init() {
	registerHandles(&salesCard{})
}
