package api

import (
	"customer/mgr/biz"
	"net/http"

	"github.com/gin-gonic/gin"
)

func salesOrderList(c *gin.Context) {
	find, err := makeFindReportDto(c)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	find.Order = "create_time desc"
	limitStartTime(find)
	resp, err := biz.SalesOrderList(find)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, resp)
}

func salesOrderExcel(c *gin.Context) {
	find, err := makeFindReportDto(c)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	limitStartTime(find)
	find.Status = nil
	err = biz.SalesOrderExcel(find, c)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
}

func salesOrderCancel(c *gin.Context) {
	err := biz.SalesOrderCancel(c.Param("id"))
	if err != nil {
		respError(c, err.Code(), err.Error())
		return
	}
	respOk(c, nil)
}

// func salesOrderSettlement(c *gin.Context) {
// 	id, err := biz.DecodeInt64(c.Param("id"))
// 	if err != nil {
// 		respError(c, http.StatusBadRequest, "Id error")
// 		return
// 	}
// 	biz.SalesOrderSettlement(id)
// 	respOk(c, nil)
// }

// func salesOrderSettlementAll(c *gin.Context) {
// 	biz.SalesOrderSettlementAll()
// 	respOk(c, nil)
// }
