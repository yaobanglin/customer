package api

import (
	"customer/mgr/biz"
	"customer/model"
	"customer/server/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

func waitAndReceiving(c *gin.Context) {
	id := c.Param("id")
	resp, err := biz.FindWaitAndReceiving(getUsername(c), id)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, resp)
}

func paymentReceiving(c *gin.Context) {
	var request *idReq
	err := c.ShouldBind(&request)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	finance := getUsername(c)
	err = biz.PaymentReceiving(request.Id, finance)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, nil)
}

func paymentConfirm(c *gin.Context) {
	var request *paymentConfirmReq
	err := c.ShouldBind(&request)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	dto := &dto.PaymentConfirmDto{
		Id:        request.Id,
		Note:      request.Note,
		Voucher:   request.Voucher,
		PayAmount: request.PayAmount,
		Finance:   getUsername(c),
	}
	err = biz.PaymentConfirm(dto)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, nil)
}

func paymentList(c *gin.Context) {
	find, err := makeFindReportDto(c)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	find.Order = "update_time desc"
	status := model.PaymentComplete
	find.Status = &status
	limitStartTime(find)
	resp, err := biz.PaymentList(find)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, resp)
}

func paymentExcel(c *gin.Context) {
	find, err := makeFindReportDto(c)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	status := model.PaymentComplete
	find.Status = &status
	limitStartTime(find)
	err = biz.PaymentExcel(find, c)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}

}
