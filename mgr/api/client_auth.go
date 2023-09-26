package api

import (
	"customer/dto"
	"customer/mgr/biz"
	"net/http"

	"github.com/gin-gonic/gin"
)

func clientAuthList(c *gin.Context) {
	find, err := makeFindReportDto(c)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := biz.ClientAuthList(find)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, resp)
}

func clientAuthUpdate(c *gin.Context) {
	var request *clientAuthUpdateReq
	if !shouldBind(c, &request) {
		return
	}
	err := biz.ClientAuthUpdate(&dto.ClientAuthCreateOrDto{
		Name:   request.Name,
		Status: request.Status,
		Type:   request.Type,
		Id:     c.Param("id"),
	})
	if err != nil {
		respError(c, err.Code(), err.Error())
		return
	}
	respOk(c, nil)
}

func clientAuthCreate(c *gin.Context) {
	var request *clientAuthCreateReq
	if !shouldBind(c, &request) {
		return
	}
	err := biz.ClientAuthCreate(&dto.ClientAuthCreateOrDto{
		Name:     request.Name,
		Status:   request.Status,
		Type:     request.Type,
		UniqueId: request.UniqueId,
	})
	if err != nil {
		respError(c, err.Code(), err.Error())
		return
	}
	respOk(c, nil)
}
