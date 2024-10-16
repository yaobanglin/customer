package biz

import (
	"customer/message"
	"customer/model"
	"customer/server/dao"
	"customer/transfer"
	"customer/utils"
	"fmt"
	"math"
	"time"

	"github.com/jander/golog/logger"
)

func SalesOrderCreate(salesOrder *model.SalesOrder) (int64, error) {
	salesOrder.Created = time.Now()
	salesOrder.Updated = salesOrder.Created
	salesOrder.Status = model.SalesOrderNotSettled
	return dao.GetSalesOrderDao().Create(salesOrder)
}

func SalesOrderNotSettledAmount(customerId int64) float64 {
	return dao.GetSalesOrderDao().StatNotSettledAmount(customerId)
}

func SalesOrderCancelLast(customerId int64, createId int64) (*model.SalesOrder, error) {
	return dao.GetSalesOrderDao().CancelLastOrder(customerId, createId)
}

func SalesOrderStatNotSettled(customerId int64) ([]model.SalesOrder, error) {
	return dao.GetSalesOrderDao().StatNotSettled(customerId)
}

func GetSalesOrderByConfirmNo(customerId int64, confirmNo string, num int64, price float64) ([]model.SalesOrder, error) {
	return dao.GetSalesOrderDao().GetSalesOrderByConfirmNo(customerId, confirmNo, num, price)
}

// func SalesOrderSettlement(customerId int64) (int64, error) {
// 	return dal.GetSalesOrderDal().Settlement(customerId)
// }

func SalesOrderSettlementMsg(customerId int64) string {
	amount, _ := CustomerFindAmount(customerId)
	str := fmt.Sprintf(`[玫瑰]Current Funding Status:[玫瑰]
[咖啡]Prepayments:%s[咖啡]
[握手]Happy Cooperation[握手]
[%s]`, utils.FormatFloat(amount), RobotOutTime())
	return str
}

func SalesOrderSettlementAll() {
	customerIds, err := dao.GetSalesOrderDao().NotSettledCustomerIds()
	if err != nil {
		logger.Error("NotSettledCustomerIds", err)
	}
	if len(customerIds) == 0 {
		return
	}
	logger.Info("SalesOrderSettlementAll", len(customerIds))
	for _, customerId := range customerIds {
		SalesOrderSettlement(customerId)
	}
	if utils.EnvBool("SILENCE_MODE", false) {
		logger.Info("SalesOrderSettlementAll SILENCE_MODE")
		return
	}
	sleep := utils.EnvInt64("SETTLEMENT_DURATION_SECOND", 60) * int64(time.Second) / int64(len(customerIds))
	sleep = int64(math.Min(float64(sleep), float64(time.Second)))
	for _, customerId := range customerIds {
		customer := CustomerFindById(customerId)
		if customer == nil {
			continue
		}
		msg := &message.SendChatMessage{
			From:    customer.UniqueId,
			Type:    message.ChatTextType,
			Message: SalesOrderSettlementMsg(customer.Id),
		}
		ids, _ := CustomerFindAccountIdsByCustomerId(customerId)
		transfer.PublishClientMsg(transfer.NewClientMsg(ids, message.ChatType, msg))
		time.Sleep(time.Duration(sleep))
	}
	logger.Info("SalesOrderSettlementAll end")
}

// func SalesOrderSettlementAll() {
// 	dao.GetSalesOrderDao().SettlementAll()
// 	status := model.CustomerStatusOn
// 	_, customers, _ := dao.GetCustomerDao().Find(&dto.FindDto{
// 		Status: &status,
// 	})
// 	if len(customers) == 0 {
// 		return
// 	}

// 	if utils.EnvBool("SILENCE_MODE", false) {
// 		return
// 	}

// 	sleep := utils.EnvInt64("SETTLEMENT_DURATION_SECOND", 60) * int64(time.Second) / int64(len(customers))
// 	sleep = int64(math.Max(float64(sleep), float64(time.Second)))
// 	for _, it := range customers {
// 		msg := &message.SendChatMessage{
// 			From:    it.UniqueId,
// 			Type:    message.ChatTextType,
// 			Message: SalesOrderSettlementMsg(it.Id),
// 		}
// 		gPushClientMsg(it.ClientAccountId, msg)
// 		time.Sleep(time.Duration(sleep))
// 	}
// }

func SalesOrderSettlement(customerId int64) error {
	_, err := dao.GetSalesOrderDao().Settlement(customerId)
	return err
}
