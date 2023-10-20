package biz

import (
	"customer/mgr/vo"
	"customer/server/biz"
	"customer/sync"
	"errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/speps/go-hashids"
)

const HashId_Salt = "fdefawfe13"
const HashId_MinLength = 6

var gKeyLock = sync.NewLocalKeyLock()

func EncodeInt64(data int64) string {
	hd := hashids.NewData()
	hd.Salt = HashId_Salt
	hd.MinLength = HashId_MinLength
	h, _ := hashids.NewWithData(hd)
	e, _ := h.EncodeInt64([]int64{data})
	return e
}

func DecodeInt64(data string) (int64, error) {
	if len(data) < HashId_MinLength {
		return 0, errors.New("error length")
	}
	hd := hashids.NewData()
	hd.Salt = HashId_Salt
	hd.MinLength = HashId_MinLength
	h, _ := hashids.NewWithData(hd)
	e, err := h.DecodeInt64WithError(data)
	if err != nil {
		return 0, err
	}
	return e[0], nil
}

func findCustomerAndCreateVo(customerId, createId int64, vo *vo.CustomerAndCreateVo) {
	customer := biz.CustomerFindById(customerId)
	if customer != nil {
		vo.CustomerId = customer.UniqueId
		vo.CustomerName = customer.Name
		// if customerId < 10001 {
		// 	vo.CustomerName += "(test)"
		// }
		vo.CustomerType = customer.Type
		vo.CustomerTypeStr = customer.TypeStr()
		vo.CustomerGroup = customer.Group
	}
	if createId != 0 {
		waiter := biz.WaiterFindById(createId)
		if waiter != nil {
			vo.CreateId = waiter.UniqueId
			vo.CreateName = waiter.Name
		}
	}
}

// var gPushClientMsg func([]int64, interface{})

func init() {
	// gPushClientMsg = queue.PublishClient
}

func setExcelHttpHeader(ctx *gin.Context, name string) {
	filename := name + "_" + time.Now().Format("20060102150405") + ".xlsx"
	ctx.Writer.Header().Add("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	ctx.Writer.Header().Add("Content-Type", "application/msexcel")
}
