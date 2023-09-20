package biz

import (
	"customer/model"
	"customer/server/dao"
	"customer/server/dto"
	"customer/server/vo"
	"customer/utils"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func salesOrderToSalesOrderVo(salesOrder *model.SalesOrder) *vo.SalesOrderVo {
	vo := &vo.SalesOrderVo{
		Id:      EncodeInt64(salesOrder.Id),
		OrderNo: salesOrder.OrderNo,
		Product: salesOrder.Product,
		Price:   fmt.Sprintf("%0.4f", salesOrder.Price),
		Num:     salesOrder.Num,
		Amount:  fmt.Sprintf("%0.4f", salesOrder.Amount),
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
	total, salesOrders, err := dao.GetSalesOrderDao().Find(find)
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
	_, salesOrders, err := dao.GetSalesOrderDao().Find(find)
	if err != nil {
		return err
	}
	records := salesOrdersToSalesOrderVos(salesOrders)
	return httpExcel[*vo.SalesOrderVo](ctx, vo.SalesOrderVo_Header, records...)
}

func SalesOrderCancel(strId string) *utils.CustomError {
	id, err := DecodeInt64(strId)
	if err != nil {
		return utils.NewCustomError(http.StatusBadRequest, err.Error())
	}
	m := dao.GetSalesOrderDao().FindById(id)
	if m == nil || m.Status != model.SalesOrderNotSettled {
		return utils.NewCustomError(http.StatusBadRequest, "id error")
	}
	err = dao.GetSalesOrderDao().CancelOrder(m)
	if err != nil {
		return utils.NewCustomError(http.StatusBadRequest, err.Error())
	}
	return nil
}
