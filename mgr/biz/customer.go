package biz

import (
	"customer/cache"
	"customer/dto"
	"customer/message"
	"customer/mgr/dao"
	"customer/mgr/vo"
	"customer/model"
	"customer/server/biz"
	"customer/transfer"
	"customer/utils"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var customerDao = dao.CustomerDao{}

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
	customerAmount, _ := customerDao.FindCustomerAmount(customer.Id)
	if customerAmount != nil {
		vo.Amount = utils.FormatFloat(customerAmount.Amount)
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
		Amount:   utils.FormatFloat(customer.Amount),
	}
	return vo
}

func CustomerList(find *dto.FindDto) (*vo.ListResponseVo[*vo.CustomerVo], error) {
	total, customers, err := customerDao.Find(find)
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
	total, customers, err := customerDao.FindJoinAmount(find)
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
	_, customers, err := customerDao.FindJoinAmount(find)
	if err != nil {
		return err
	}
	excel := NewExcel()
	err = excel.SetSheetRow(vo.CustomerVo_Header)
	if err != nil {
		return err
	}
	for _, it := range customers {
		if it.Id != 10000 {
			excel.SetSheetRow(customerToCustomerVo1(&it).ToExcelRow())
		}
	}
	setExcelHttpHeader(ctx, "customers")
	return excel.Write(ctx.Writer)
}

func CustomerUpdate(customer *model.Customer) error {
	err := customerDao.Update(customer)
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
	transfer.PublishClientMsg(transfer.NewClientMsg(ids, message.ChatType, &message.SendChatMessage{
		Message: msg,
		Type:    int64(_type),
		From:    customer.UniqueId,
	}))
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
	ids, _ := biz.CustomerFindAccountIdsByCustomerId(m.Id)
	transfer.PublishClientMsg(transfer.NewClientMsg(ids, message.FindFriendType, sendData))
	return nil
}

func CustomerCreateAmountSnapshot() error {
	return customerDao.CreateAmountSnapshot()
}

func CustomerSnapshotExcel(ctx *gin.Context, date time.Time) error {
	customers, err := customerDao.FindAmountSnapshot(date)
	if err != nil {
		return err
	}
	excel := NewExcel()
	err = excel.SetSheetRow(vo.CustomerVo_Header)
	if err != nil {
		return err
	}
	for _, it := range customers {
		if it.Id != 10000 {
			excel.SetSheetRow(customerToCustomerVo1(&it).ToExcelRow())
		}
	}
	// setExcelHttpHeader(ctx, "customer_snapshots")
	filename := "customer_snapshots_" + time.Now().Format("20060102") + ".xlsx"
	ctx.Writer.Header().Add("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	ctx.Writer.Header().Add("Content-Type", "application/msexcel")
	return excel.Write(ctx.Writer)
}
