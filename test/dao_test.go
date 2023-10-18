package main

import (
	"customer/server/dao"

	"math/rand"
	"testing"
)

func TestCustomer(t *testing.T) {
	// customer := &model.Customer{
	// 	UniqueId: "19388042421@chatroom",
	// 	Name:     "矿工对接",
	// 	Type:     1,
	// 	Status:   1,
	// }
	// t.Log(gCustomerService.Create(customer))
	customer := dao.GetCustomerDao().FindByUniqueId("19388042421@chatroom")
	t.Log(customer)

}
func GenerateIntA1() chan int {
	ch := make(chan int, 10)
	go func() {
		for {
			ch <- rand.Int()
		}
	}()
	return ch
}

func TestSalesOrder(t *testing.T) {
	// salesOrder := &model.SalesOrder{
	// 	CustomerId: 112,
	// 	OrderNo:    fmt.Sprintf("%d", <-GenerateIntA()),
	// 	Product:    "AE1",
	// 	Price:      6.15,
	// 	Num:        10,
	// 	CreateId:   1,
	// }
	// t.Log(gSalesOrderService.Create(salesOrder))
	// salesOrder.OrderNo = fmt.Sprintf("%d", <-GenerateIntA())
	// salesOrder.Product = "AE1"
	// salesOrder.Price = 6.5
	// t.Log(gSalesOrderService.Create(salesOrder))
	// t.Log(gSalesOrderService.StatNotSettled(salesOrder.CustomerId))
	// time.Sleep(30 * time.Second)
	// t.Log(gSalesOrderService.CancelLastOrder(salesOrder.CustomerId, salesOrder.CreateId))
	// t.Log(gSalesOrderService.StatNotSettled(salesOrder.CustomerId))
	t.Log(dao.GetSalesOrderDao().Settlement(112))
}

func TestPayment1(t *testing.T) {
	// payment := &model.Payment{
	// 	CustomerId: 112,
	// 	CreateId:   1,
	// 	OrderNo:    fmt.Sprintf("%d", <-GenerateIntA()),
	// 	BankInfo:   "xxxx",
	// 	PayAmount:  200,
	// }
	// id, err := gPaymentServcie.Create(payment)
	// t.Log(id, err)
	// if err != nil {
	// 	return
	// }
	// time.Sleep(30 * time.Second)
	// t.Log(gPaymentServcie.Receiving(id, 10))
	// t.Log(gPaymentServcie.Receiving(id, 10))
	// time.Sleep(30 * time.Second)
	// t.Log(gPaymentServcie.PayAmount(&model.Payment{
	// 	Id:         id,
	// 	CustomerId: 112,
	// 	PayAmount:  200,
	// 	Note:       "xxxx",
	// }))
	// t.Log(gPaymentServcie.PayAmount(&model.Payment{
	// 	Id:         id,
	// 	CustomerId: 112,
	// 	PayAmount:  200,
	// 	Note:       "xxxx",
	// }))
	// time.Sleep(30 * time.Second)
	// id, err = gPaymentServcie.Create(payment)
	// t.Log(id, err)
	// if err != nil {
	// 	return
	// }
	// t.Log(dao.GetPaymentDao().Receiving(6, "admin"))
	// t.Log(dao.GetPaymentDao().PayConfirmAmount(&model.Payment{
	// 	Id:         6,
	// 	CustomerId: 112,
	// 	PayAmount:  1200,
	// 	Note:       "xxxx",
	// }))
}

func TestFindSalesOrder(t *testing.T) {
	// tm := time.Now()
	// status := model.SalesOrderNotSettled
	// count, orders, err := dao.GetSalesOrderDao().Find(&dto.FindDto{
	// 	Status: &status,
	// 	// StartTime: &tm,
	// 	// EndTime: &tm,
	// })
	// t.Log(count, orders, err)
}

func TestFindPayment(t *testing.T) {
	// tm := time.Now()
	// status := int16(model.PaymentComplete)
	// count, models, err := dao.GetPaymentDao().Find(&dto.FindDto{
	// 	Status: &status,
	// 	// StartTime: &tm,
	// 	// EndTime: &tm,
	// 	PageSize: 1,
	// })
	// t.Log(count, models, err)
}

func TestFindWaitAndReceiving1(t *testing.T) {
	// t.Log(dao.GetPaymentDao().FindWaitAndReceiving("admin", 0))
	// t.Log(time.Time{}.Unix())
}

func TestFindCustomer1(t *testing.T) {
	// t.Log(dao.GetCustomerDao().Find(&dto.FindDto{}))
}

func TestJson(t *testing.T) {
	// var models []model.Customer1
	// err := worm.Table(model.CustomerTableName+" AS a").Select(" a.id as id,a.unique_id as unique_id, a.name as name,a.type as type,a.group_id as group_id,a.status as status,a.create_time as create_time,b.update_time as update_time,b.amount as amount").Join("customer_amounts", "AS b", "a.id = b.id").OrderBy("b.amount").FindModel(&models)
	// if err != nil {
	// 	t.Error(err)
	// 	return
	// }
	// t.Log(models)
	// t.Log(GetCustomerDao().FindJoinAmount(&dto.FindDto{
	// 	Page:     1,
	// 	PageSize: 10,
	// }))
}
