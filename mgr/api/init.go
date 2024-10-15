package api

import "github.com/gin-gonic/gin"

func Init(group *gin.RouterGroup) {
	group.Group("/api/wxrobot").POST("chat/:id/send", pushMsg)
	group = group.Group("/api/wxrobot")
	group.Use(TokenMiddleware)
	group.POST("order/list", salesOrderList)
	group.POST("order/excel", salesOrderExcel)
	group.PUT("order/process/data", salesOrderProcessData)
	// group.PUT("order/settlement/:id", salesOrderSettlement)
	// group.PUT("order/settlement/all", salesOrderSettlementAll)

	group.POST("payment/list", paymentList)
	group.POST("payment/wait", waitAndReceiving)
	group.POST("payment/excel", paymentExcel)
	group.PUT("payment/receiving", paymentReceiving)
	group.PUT("payment/confirm", paymentConfirm)

	group.POST("customer/list", customerList)
	group.POST("customer/excel", customerExcel)
	group.GET("customer/snapshot/excel", customerSnapshotExcel)
	group.POST("customer/payment", customerPayment)
	group.PUT("customer/:id", customerUpdate)
	group.PUT("customer/sync/info/:id", customerSyncInfo)
	// group.PUT("customer/sync/info/all", customerSyncInfoAll)
	group.POST("customer/push/msg/:id", pushMsg)

	group.POST("waiter/list", waiterList)
	group.PUT("waiter/:id", waiterUpdate)
	group.POST("waiter/create", waiterCreate)
	group.DELETE("waiter/:id", waiterDelete)

	group.POST("client/list", clientAuthList)
	group.PUT("client/:id", clientAuthUpdate)

	group.POST("client/account/list", clientAccountList)
	group.PUT("client/account/:id", clientAccountUpdate)
	group.PUT("client/account/sync/info/:id", clientAccountSyncInfo)
	// group.PUT("client/accounts/msg/clear/:day", accountsMsgClear)

}
