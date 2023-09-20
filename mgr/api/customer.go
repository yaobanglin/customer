package api

import (
	"customer/mgr/biz"
	"customer/model"
	"customer/server/dto"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func customerList(c *gin.Context) {
	find, err := makeFindReportDto(c)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	find.Order = "a.status desc,b.amount"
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
	err = biz.CustomerExcel(find, c)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}

}

func customerPayment(c *gin.Context) {
	var request *paymentConfirmReq
	err := c.ShouldBind(&request)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	dto := &dto.PaymentConfirmDto{
		Id:        request.Id,
		Note:      request.Note,
		PayAmount: request.PayAmount,
		Finance:   getUsername(c),
		Voucher:   request.Voucher,
	}
	_, err = biz.PaymentCreateAndConfirm(dto)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, nil)
}

func customerUpdate(c *gin.Context) {
	var request *customerUpdateReq
	err := c.ShouldBind(&request)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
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
