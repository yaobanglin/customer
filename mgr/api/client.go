package api

import (
	"customer/mgr/biz"
	"net/http"

	"github.com/gin-gonic/gin"
)

func clientList(c *gin.Context) {
	find, err := makeFindReportDto(c)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := biz.ClientList(find)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, resp)
}

func clientUpdate(c *gin.Context) {
}
