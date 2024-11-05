package biz

import (
	"bytes"
	"compress/gzip"
	"customer/utils"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/jander/golog/logger"
)

type ConfirmOrder struct {
	Id               uint64
	No               string
	Product          string
	Num              int64
	Price            float64
	CustomerUniqueId string
	CustomerName     string
}

type ConfirmOrderResp struct {
	Code    int64  `json:"code"`
	Message string `json:"message"`
}

var confirmOrderTimeout = time.Duration(utils.EnvInt("CONFIRM_ORDER_TIMEOUT", 30)) * time.Second
var client = &http.Client{
	Transport: &http.Transport{
		Dial: (&net.Dialer{
			Timeout:   confirmOrderTimeout,
			KeepAlive: confirmOrderTimeout,
		}).Dial,
		TLSHandshakeTimeout:   confirmOrderTimeout,
		ResponseHeaderTimeout: confirmOrderTimeout,
		ExpectContinueTimeout: confirmOrderTimeout,
	},
	Timeout: confirmOrderTimeout,
}

type ConfirmOrderBiz interface {
	Do(order *ConfirmOrder) (bool, error)
}

type testConfirmOrderBiz struct {
}

func (biz *testConfirmOrderBiz) Do(order *ConfirmOrder) (bool, error) {
	switch rand.Intn(3) {
	case 0:
		return true, nil
	case 1:
		return false, errors.New("编号不存在")
	case 2:
		return false, errors.New("此编号已记过账")
	}
	return false, errors.New("未知错误")
}

func NewConfirmOrderBiz() ConfirmOrderBiz {
	return &thirdPartyConfirmOrderBiz{}
}

type thirdPartyConfirmOrderBiz struct {
}

func (biz *thirdPartyConfirmOrderBiz) Do(order *ConfirmOrder) (bool, error) {
	data := map[string]any{
		"authCode":        utils.EnvString("CONFIRM_ORDER_AUTH_CODE", "OAR_s8d4DGCnD00Vz9ejwXDz"),
		"authKey":         utils.EnvString("CONFIRM_ORDER_AUTH_KEY", "58IB7XoeNdFHalVVHfKloftszOtS5DnV"),
		"serialNo":        order.No,
		"recordFaceValue": order.Num,
		"recordRate":      order.Price,
		"customerName":    order.CustomerName,
	}
	datas, err := json.Marshal(data)
	url := fmt.Sprintf("%s/api/group_inner_http/auto/settled_order", utils.EnvString("CONFIRM_ORDER_AUTH_HOST", "http://api.ttcard.store"))
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(datas))
	if err != nil {
		logger.Error("NewRequest", err)
		return false, err
	}
	req.Header.Add("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("client.Do", err)
		return false, err
	}
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("StatusCode = %d", resp.StatusCode)
	}
	var confirmOrderResp *ConfirmOrderResp
	datas, err = biz.readAll(resp)
	err = json.Unmarshal(datas, &confirmOrderResp)
	if err != nil {
		logger.Error("Unmarshal", err, string(datas))
		return false, err
	}
	if confirmOrderResp.Code != 1 {
		logger.Error(&confirmOrderResp, string(datas))
		message := confirmOrderResp.Message
		if len(message) == 0 {
			message = fmt.Sprintf("code = %d", confirmOrderResp.Code)
		}
		return false, errors.New(message)
	}
	return true, nil
}

func (biz *thirdPartyConfirmOrderBiz) readAll(resp *http.Response) (bytes []byte, err error) {
	defer resp.Body.Close()
	if strings.Contains(resp.Header.Get("content-encoding"), "gzip") {
		compressedReader, err1 := gzip.NewReader(resp.Body)
		if err1 != nil {
			err = err1
			return
		}
		bytes, err = io.ReadAll(compressedReader)
	} else {
		bytes, err = io.ReadAll(resp.Body)
	}
	return
}
