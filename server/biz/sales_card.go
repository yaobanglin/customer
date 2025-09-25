package biz

import (
	"bytes"
	"customer/model"
	"customer/server/dao"
	"customer/utils"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jander/golog/logger"
	"github.com/panjf2000/ants"
)

var notify_routine_pool, _ = ants.NewPool(10)

func SalesCardCreate(salesCard *model.SalesCard) (int64, error) {
	salesCard.Created = time.Now()
	salesCard.Updated = salesCard.Created
	if utils.EnvBool("NOTIFY_THIRD_SALES_CARD", true) {
		notify_routine_pool.Submit(func() {
			notifyThirdSalesCard(salesCard)
		})
	}
	return dao.GetSalesCardDao().Create(salesCard)
}

func GetSalesCardByOrderNo(customerId int64, confirmNo string) ([]model.SalesCard, error) {
	return dao.GetSalesCardDao().GetSalesCardByOrderNo(customerId, confirmNo)
}

func notifyThirdSalesCard(salesCard *model.SalesCard) {
	data := map[string]any{
		"authCode": utils.EnvString("CONFIRM_ORDER_AUTH_CODE", "OAR_s8d4DGCnD00Vz9ejwXDz"),
		"authKey":  utils.EnvString("CONFIRM_ORDER_AUTH_KEY", "58IB7XoeNdFHalVVHfKloftszOtS5DnV"),
		"serialNo": salesCard.ConfirmNo,
	}
	datas, _ := json.Marshal(data)
	url := fmt.Sprintf("%s/api/group_inner_http/auto/start_record", utils.EnvString("CONFIRM_ORDER_AUTH_HOST", "http://api.ttcard.store"))
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(datas))
	if err != nil {
		logger.Error("notifyThirdSalesCard", "NewRequest", err)
		return
	}
	req.Header.Add("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("notifyThirdSalesCard", "client.Do", err)
		return
	}
	if resp.StatusCode != http.StatusOK {
		logger.Error("notifyThirdSalesCard", "StatusCode =", resp.StatusCode)
		return
	}
	datas, err = respReadAll(resp)
	if err != nil {
		logger.Error("notifyThirdSalesCard", "respReadAll", err)
		return
	}
	var confirmOrderResp *ConfirmOrderResp
	err = json.Unmarshal(datas, &confirmOrderResp)
	if err != nil {
		logger.Error("notifyThirdSalesCard", "Unmarshal", err, string(datas))
		return
	}
	if confirmOrderResp.Code != 1 {
		// logger.Error(&confirmOrderResp, string(datas))
		message := confirmOrderResp.Message
		if len(message) == 0 {
			message = fmt.Sprintf("code = %d", confirmOrderResp.Code)
		}
		logger.Error("notifyThirdSalesCard", "resp", errors.New(message))
	}
	// logger.Debug("notifyThirdSalesCard", "resp", string(datas))

}
