package biz

import (
	"customer/cache"
	"customer/message"
	"customer/model"
	"customer/server/biz"
	"customer/server/dao"
	"customer/server/dto"
	"customer/server/vo"
	"customer/utils"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func customerToCustomerVo(customer *model.Customer) *vo.CustomerVo {
	vo := &vo.CustomerVo{
		Id:       EncodeInt64(customer.Id),
		Name:     customer.Name,
		UniqueId: customer.UniqueId,
		Status:   customer.Status,
		Type:     customer.Type,
		TypeStr:  customer.TypeStr(),
		Group:    customer.Group,
		Created:  utils.JsonTime(customer.Created),
	}
	customerAmount, _ := dao.GetCustomerDao().FindCustomerAmount(customer.Id)
	if customerAmount != nil {
		vo.Amount = fmt.Sprintf("%0.4f", customerAmount.Amount)
		vo.Updated = utils.JsonTime(customerAmount.Updated)
	} else {
		vo.Updated = utils.JsonTime(customer.Updated)
	}
	return vo
}

func customerToCustomerVo1(customer *model.Customer1) *vo.CustomerVo {
	vo := &vo.CustomerVo{
		Id:       EncodeInt64(customer.Id),
		Name:     customer.Name,
		UniqueId: customer.UniqueId,
		Status:   customer.Status,
		Type:     customer.Type,
		TypeStr:  customer.TypeStr(),
		Group:    customer.Group,
		Updated:  utils.JsonTime(customer.Updated),
		Created:  utils.JsonTime(customer.Created),
		Amount:   fmt.Sprintf("%0.4f", customer.Amount),
	}
	return vo
}

func CustomerList(find *dto.FindDto) (*vo.ListResponseVo[*vo.CustomerVo], error) {
	total, customers, err := dao.GetCustomerDao().Find(find)
	if err != nil {
		return nil, err
	}
	records := make([]*vo.CustomerVo, 0, len(customers))
	for _, it := range customers {
		records = append(records, customerToCustomerVo(&it))
	}
	resp := &vo.ListResponseVo[*vo.CustomerVo]{
		Records:  records,
		Page:     find.Page,
		PageSize: find.PageSize,
		Total:    total,
	}
	return resp, nil
}

func CustomerListJoinAmount(find *dto.FindDto) (*vo.ListResponseVo[*vo.CustomerVo], error) {
	total, customers, err := dao.GetCustomerDao().FindJoinAmount(find)
	if err != nil {
		return nil, err
	}
	records := make([]*vo.CustomerVo, 0, len(customers))
	for _, it := range customers {
		records = append(records, customerToCustomerVo1(&it))
	}
	resp := &vo.ListResponseVo[*vo.CustomerVo]{
		Records:  records,
		Page:     find.Page,
		PageSize: find.PageSize,
		Total:    total,
	}
	return resp, nil
}

func CustomerExcel(find *dto.FindDto, ctx *gin.Context) error {
	_, customers, err := dao.GetCustomerDao().Find(find)
	if err != nil {
		return err
	}
	records := make([]*vo.CustomerVo, 0, len(customers))
	for _, it := range customers {
		records = append(records, customerToCustomerVo(&it))
	}
	return httpExcel[*vo.CustomerVo](ctx, vo.CustomerVo_Header, records...)
}

func CustomerUpdate(customer *model.Customer) error {
	err := dao.GetCustomerDao().Update(customer)
	if err == nil {
		cache.Del(cache.GenerateKey(model.CustomerTableName, customer.Id))
	}
	return err
}

func CustomerPushMsg(id int64, msg string) *utils.CustomError {
	if len(msg) == 0 {
		return utils.NewCustomError(http.StatusBadRequest, "msg Is empty")
	}
	customer := biz.CustomerFindById(id)
	if customer == nil {
		return utils.NewCustomError(http.StatusBadRequest, "id error")
	}
	_type := message.ChatTextType
	if strings.Contains(msg, "base64,") {
		msg = strings.Split(msg, "base64,")[1]
		_type = message.ChatImgType
	}
	ids, _ := biz.CustomerFindAccountIdsByCustomerId(customer.Id)
	gPushClientMsg(ids, &message.SendChatMessage{
		Message: msg,
		Type:    int64(_type),
		From:    customer.UniqueId,
	})
	return nil
}

func CustomerSyncInfo(strId string) *utils.CustomError {
	id, err := DecodeInt64(strId)
	if err != nil {
		return utils.NewCustomError(http.StatusBadRequest, err.Error())
	}
	m := biz.CustomerFindById(id)
	if m == nil {
		return utils.NewCustomError(http.StatusBadRequest, "id error")
	}
	sendData := map[string]string{
		"wxid": m.UniqueId,
	}
	bytes, err := message.BuilderWebSocketPacket(message.FindFriendType, sendData)
	if err != nil {
		return utils.NewCustomError(http.StatusInternalServerError, err.Error())
	}
	ids, _ := biz.CustomerFindAccountIdsByCustomerId(m.Id)
	gPushClientMsg(ids, bytes)
	return nil
}
