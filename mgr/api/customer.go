package api

import (
	"customer/dto"
	"customer/mgr/biz"
	"customer/model"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func customerList(c *gin.Context) {
	find, err := makeFindReportDto(c)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	find.Order = "a.status desc,b.amount,a.create_time desc"
	resp, err := biz.CustomerListJoinAmount(find)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, resp)
}

func customerExcel(c *gin.Context) {
	find, err := makeFindReportDto(c)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	find.Order = "a.status desc,b.amount,a.create_time desc"
	err = biz.CustomerExcel(find, c)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}

}

func customerSnapshotExcel(c *gin.Context) {
	date := time.Now()
	if date.Hour() < 10 {
		date.Add(time.Hour * -24)
	}
	err := biz.CustomerSnapshotExcel(c, date)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
}

func customerPayment(c *gin.Context) {
	var request *paymentConfirmReq
	if !shouldBind(c, &request) {
		return
	}
	dto := &dto.PaymentConfirmDto{
		Id:        request.Id,
		Note:      request.Note,
		PayAmount: request.PayAmount,
		Finance:   getUsername(c),
		Voucher:   request.Voucher,
	}
	_, err := biz.PaymentCreateAndConfirm(dto)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, nil)
}

func customerUpdate(c *gin.Context) {
	var request *customerUpdateReq
	if !shouldBind(c, &request) {
		return
	}
	id, err := biz.DecodeInt64(c.Param("id"))
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	customer := &model.Customer{
		Id:     id,
		Name:   strings.TrimSpace(request.Name),
		Type:   request.Type,
		Status: request.Status,
		Group:  strings.TrimSpace(request.Group),
	}
	err = biz.CustomerUpdate(customer)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, nil)
}

func pushMsg(c *gin.Context) {
	id, err := biz.DecodeInt64(c.Param("id"))
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	var request *pushMsgReq
	err = c.ShouldBind(&request)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	err1 := biz.CustomerPushMsg(id, request.Note)
	if err1 != nil {
		respError(c, err1.Code(), err1.Error())
		return
	}
	respOk(c, nil)
}

func customerSyncInfo(c *gin.Context) {
	err := biz.CustomerSyncInfo(c.Param("id"))
	if err != nil {
		respError(c, err.Code(), err.Error())
		return
	}
	respOk(c, nil)
}
