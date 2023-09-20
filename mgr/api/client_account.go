package api

import (
	"customer/mgr/biz"
	"net/http"

	"github.com/gin-gonic/gin"
)

func clientAccountList(c *gin.Context) {
	find, err := makeFindReportDto(c)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := biz.ClientAccountList(find)
	if err != nil {
		respError(c, http.StatusServiceUnavailable, err.Error())
		return
	}
	respOk(c, resp)
}

func clientAccountUpdate(c *gin.Context) {
}

// func accountsMsgClear(c *gin.Context) {
// 	day, err := strconv.ParseInt(c.Param("day"), 10, 32)
// 	if err != nil {
// 		respError(c, http.StatusBadRequest, err.Error())
// 		return
// 	}
// 	websocket.ClientMsgClear(int(day))
// 	respOk(c, nil)
// }

func clientAccountSyncInfo(c *gin.Context) {
	err := biz.ClientAccountSyncInfo(c.Param("id"))
	if err != nil {
		respError(c, err.Code(), err.Error())
		return
	}
	respOk(c, nil)
}
