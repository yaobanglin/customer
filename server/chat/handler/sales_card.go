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

type salesCard struct {
	kefuHandle
}

func (h *salesCard) Analysis(instruct string) ([]string, error) {
	instruct = strings.TrimSpace(instruct)
	reg := regexp.MustCompile(`^([a-zA-Z0-9\s\-]{10,})\s+([\d]+\.*[\d]*[A-Z\-a-z]+)\s+#([0-9a-zA-Z]{6})$`)
	result := reg.FindAllStringSubmatch(instruct, -1)
	if len(result) == 0 || len(result[0]) < 4 {
		return nil, errors.New("")
	}
	return result[0][1:], nil
}

func (h *salesCard) Handle(data *ChatData) string {
	_, err := biz.SalesCardCreate(&model.SalesCard{
		CustomerId:      data.Customer.Id,
		CreateId:        data.Waiter.Id,
		CardNo:          fmt.Sprintf("%d", data.Id),
		ConfirmNo:       data.Args[2],
		Price:           data.Args[1],
		Product:         data.Args[0],
		ClientAccountId: data.AccountId,
	})
	if err != nil {
		logger.Error("SalesCardCreate", data.Args, err)
	}
	return ""
}

func (h *salesCard) Describe() string {
	return ""
}

func init() {
	registerHandles(&salesCard{})
}
