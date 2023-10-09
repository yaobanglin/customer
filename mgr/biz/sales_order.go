package biz

import (
	"customer/dto"
	"customer/mgr/dao"
	"customer/mgr/vo"
	"customer/model"
	"customer/utils"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

var salesOrderDao = dao.SalesOrderDao{}

func salesOrderToSalesOrderVo(salesOrder *model.SalesOrder) *vo.SalesOrderVo {
	vo := &vo.SalesOrderVo{
		Id:      EncodeInt64(salesOrder.Id),
		OrderNo: salesOrder.OrderNo,
		Product: salesOrder.Product,
		Price:   utils.FormatFloat(salesOrder.Price),
		Num:     salesOrder.Num,
		Amount:  utils.FormatFloat(salesOrder.Amount),
		Status:  salesOrder.Status,
		Created: utils.ToJsonTime(salesOrder.Created),
	}
	findCustomerAndCreateVo(salesOrder.CustomerId, salesOrder.CreateId, &vo.CustomerAndCreateVo)
	return vo
}
func salesOrdersToSalesOrderVos(salesOrders []model.SalesOrder) []*vo.SalesOrderVo {
	datas := make([]*vo.SalesOrderVo, 0, len(salesOrders))
	for _, it := range salesOrders {
		vo := salesOrderToSalesOrderVo(&it)
		datas = append(datas, vo)
	}
	return datas
}

func SalesOrderList(find *dto.FindDto) (*vo.ListResponseVo[*vo.SalesOrderVo], error) {
	total, salesOrders, err := salesOrderDao.Find(find)
	if err != nil {
		return nil, err
	}
	resp := &vo.ListResponseVo[*vo.SalesOrderVo]{
		Records:  salesOrdersToSalesOrderVos(salesOrders),
		Page:     find.Page,
		PageSize: find.PageSize,
		Total:    total,
	}
	return resp, nil
}

func SalesOrderExcel(find *dto.FindDto, ctx *gin.Context) error {
	_, salesOrders, err := salesOrderDao.Find(find)
	if err != nil {
		return err
	}
	excel := NewExcel()
	err = excel.SetSheetHeader(vo.SalesOrderVo_Header)
	if err != nil {
		return err
	}
	for _, it := range salesOrders {
		if it.CustomerId != 10000 {
			vo := salesOrderToSalesOrderVo(&it)
			excel.SetSheetRow(vo.ToExcelRow())
		}
	}
	filename := "sales_orders_" + time.Now().Format("20060102150405") + ".xlsx"
	ctx.Writer.Header().Add("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	ctx.Writer.Header().Add("Content-Type", "application/msexcel")
	return excel.Write(ctx.Writer)
}
