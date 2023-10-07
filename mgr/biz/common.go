package biz

import (
	"customer/mgr/vo"
	"customer/queue"
	"customer/server/biz"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/speps/go-hashids"
	"github.com/xuri/excelize/v2"
)

const HashId_Salt = "fdefawfe13"
const HashId_MinLength = 6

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

func toExcel[T vo.ExcelRow](headers *[]interface{}, datas ...T) (excel *excelize.File, err error) {
	excel = excelize.NewFile()
	err = excel.SetSheetRow("Sheet1", "A1", headers)
	if err != nil {
		return
	}
	for idx, it := range datas {
		axis := fmt.Sprintf("A%d", idx+2)
		_ = excel.SetSheetRow("Sheet1", axis, it.ToExcelRow())
	}
	return
}

func writeExcel[T vo.ExcelRow](writer io.Writer, headers *[]interface{}, datas ...T) (err error) {
	file, err := toExcel[T](headers, datas...)
	if err != nil {
		return err
	}
	err = file.Write(writer)
	return err
}

func httpExcel[T vo.ExcelRow](ctx *gin.Context, headers *[]interface{}, datas ...T) (err error) {
	file, err := toExcel[T](headers, datas...)
	if err != nil {
		return err
	}
	filename := time.Now().Format("20060102150405") + ".xlsx"
	ctx.Writer.Header().Add("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	ctx.Writer.Header().Add("Content-Type", "application/msexcel")
	err = file.Write(ctx.Writer)
	return err
}

var gPushClientMsg func([]int64, interface{})

func init() {
	gPushClientMsg = queue.PublishClient
}
