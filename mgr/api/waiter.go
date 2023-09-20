package api

import (
	"customer/mgr/biz"
	"customer/server/dto"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func waiterList(c *gin.Context) {
	find, err := makeFindReportDto(c)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := biz.WaiterList(find)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, resp)
}

func waiterCreate(c *gin.Context) {
	var request *waiterCreateOrUp
	err := c.ShouldBind(&request)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	waiter := &dto.WaiterCreateOrUpDto{
		Name:     strings.TrimSpace(request.Name),
		UniqueId: strings.TrimSpace(request.UniqueId),
		Status:   request.Status,
	}
	err = biz.WaiterCreate(waiter)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, nil)
}

func waiterUpdate(c *gin.Context) {
	var request *waiterCreateOrUp
	err := c.ShouldBind(&request)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	id := c.Param("id")
	if len(id) == 0 {
		respError(c, http.StatusBadRequest, "Id error")
		return
	}
	waiter := &dto.WaiterCreateOrUpDto{
		Name:     request.Name,
		UniqueId: request.UniqueId,
		Status:   request.Status,
		Id:       id,
	}
	err = biz.WaiterUpdate(waiter)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, nil)
}

func waiterDelete(c *gin.Context) {
	id := c.Param("id")
	if len(id) == 0 {
		respError(c, http.StatusBadRequest, "Id error")
		return
	}
	err := biz.WaiterDelete(id)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, nil)
}
