package biz

import (
	"customer/dto"
	"customer/message"
	"customer/mgr/dao"
	"customer/mgr/vo"
	"customer/model"
	"customer/server/biz"
	"customer/transfer"
	"customer/utils"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jander/golog/logger"
)

var paymentDao = dao.PaymentDao{}

func paymentToPaymentVo(payment *model.Payment) *vo.PaymentVo {
	vo := &vo.PaymentVo{
		Id:           EncodeInt64(payment.Id),
		OrderNo:      payment.OrderNo,
		BankInfo:     payment.BankInfo,
		PayAmount:    utils.FormatFloat(payment.PayAmount),
		BeforeAmount: utils.FormatFloat(payment.BeforeAmount),
		FinanceName:  payment.Finance,
		Note:         payment.Note,
		Created:      utils.JsonTime(payment.Created),
		Updated:      utils.JsonTime(payment.Updated),
	}
	findCustomerAndCreateVo(payment.CustomerId, 0, &vo.CustomerAndCreateVo)
	return vo
}

func PaymentList(find *dto.FindDto) (*vo.ListResponseVo[*vo.PaymentVo], error) {
	total, payments, err := paymentDao.Find(find)
	if err != nil {
		return nil, err
	}
	records := make([]*vo.PaymentVo, 0, len(payments))
	for _, it := range payments {
		records = append(records, paymentToPaymentVo(&it))
	}
	resp := &vo.ListResponseVo[*vo.PaymentVo]{
		Records:  records,
		Page:     find.Page,
		PageSize: find.PageSize,
		Total:    total,
	}
	return resp, nil
}

func FindWaitAndReceiving(finance string, lastId string) ([]*vo.PaymentVo, error) {
	id := int64(0)
	if len(lastId) > 0 {
		var err error
		id, err = DecodeInt64(lastId)
		if err != nil {
			return nil, err
		}
	}
	payments, err := paymentDao.FindWaitAndReceiving(finance, id)
	if err != nil {
		return nil, err
	}
	records := make([]*vo.PaymentVo, 0, len(payments))
	for _, it := range payments {
		vo := paymentToPaymentVo(&it)
		amount, _ := biz.CustomerFindAmount(it.CustomerId)
		vo.PayAmount = utils.FormatFloat(amount)
		records = append(records, vo)
	}
	return records, nil
}

func PaymentReceiving(id string, finance string) error {
	dbId, err := DecodeInt64(id)
	if err != nil {
		return err
	}
	rows, err := paymentDao.Receiving(dbId, finance)
	if rows == 0 {
		return errors.New("")
	}
	return err
}

func PaymentSendMsg(payment *model.Payment, voucher string) {
	customer := biz.CustomerFindById(payment.CustomerId)
	if customer == nil {
		return
	}
	amount, _ := customerDao.FindAmount(payment.CustomerId)
	ids, _ := biz.CustomerFindAccountIdsByCustomerId(payment.CustomerId)
	var text string
	switch customer.Type {
	case model.CustomerTypeBuy:
		text = fmt.Sprintf(`[玫瑰]财务已收到客户打款:rmb+%s[玫瑰]
Prepayment:%s
[%s]`, utils.FormatFloat(payment.PayAmount), utils.FormatFloat(amount), biz.RobotOutTime())
	case model.CustomerTypeSell:
		if len(voucher) > 0 {
			transfer.PublishClientMsg(transfer.NewClientMsg(ids, message.ChatType, &message.SendChatMessage{
				Message: voucher,
				Type:    message.ChatImgType,
				From:    customer.UniqueId,
			}))
		}
		text = fmt.Sprintf(`[玫瑰]财务已回应打款请求[rmb+%s][玫瑰]
Prepayment:%s
[%s]`, utils.FormatFloat(payment.PayAmount), utils.FormatFloat(amount), biz.RobotOutTime())
	default:
		return
	}

	transfer.PublishClientMsg(transfer.NewClientMsg(ids, message.ChatType, &message.SendChatMessage{
		Message: text,
		Type:    message.ChatTextType,
		From:    customer.UniqueId,
	}))
}

func PaymentSaveVoucher(dto *dto.PaymentConfirmDto) (path string, err error) {
	var bytes []byte
	bytes, err = base64.StdEncoding.DecodeString(dto.Voucher)
	if err != nil {
		return
	}
	uploadPath := utils.EnvString("UPLOAD_PATH", "/home/upload")
	savePath := fmt.Sprintf("%s%cimg%c", uploadPath, os.PathSeparator, os.PathSeparator)
	savePath = fmt.Sprintf("%s%s%c", savePath, time.Now().Format("2006-01"), os.PathSeparator)
	savePath = fmt.Sprintf("%s%s.png", savePath, dto.Id)
	utils.EnsureDirExist(savePath)
	err = os.WriteFile(savePath, bytes, fs.ModePerm)
	if err != nil {
		logger.Error("PaymentSaveVoucher", err)
	}
	savePath = savePath[len(uploadPath):]
	if os.PathSeparator != '/' {
		savePath = strings.ReplaceAll(savePath, "\\", "/")
	}
	path = savePath
	return
}

func PaymentCancel(id string) error {
	dbId, err := DecodeInt64(id)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("payment_%d", dbId)
	gKeyLock.Lock(key)
	defer gKeyLock.Unlock(key)
	rows, err := paymentDao.PaymentCancel(dbId)
	if err == nil && rows == 0 {
		return errors.New("fail")
	}
	return err
}

func PaymentConfirm(dto *dto.PaymentConfirmDto) error {
	dbId, err := DecodeInt64(dto.Id)
	if err != nil {
		return err
	}
	var path string
	if len(dto.Voucher) > 0 {
		dto.Voucher = strings.Split(dto.Voucher, "base64,")[1]
		path, _ = PaymentSaveVoucher(dto)
	}
	payment := &model.Payment{
		Id:        dbId,
		PayAmount: dto.PayAmount,
		Finance:   dto.Finance,
		Note:      dto.Note,
		Voucher:   path,
	}
	key := fmt.Sprintf("payment_%d", dbId)
	gKeyLock.Lock(key)
	defer gKeyLock.Unlock(key)
	rows, err := paymentDao.PayConfirmAmount(payment)
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("fail")
	}
	PaymentSendMsg(payment, dto.Voucher)
	return err
}

func PaymentExcel(find *dto.FindDto, ctx *gin.Context) error {
	_, payments, err := paymentDao.Find(find)
	if err != nil {
		return err
	}
	excel := NewExcel()
	err = excel.SetSheetRow(vo.PaymentVo_Header)
	if err != nil {
		return err
	}
	for _, it := range payments {
		if it.CustomerId != 10000 {
			excel.SetSheetRow(paymentToPaymentVo(&it).ToExcelRow())
		}
	}
	setExcelHttpHeader(ctx, "payments")
	return excel.Write(ctx.Writer)
}

func PaymentCreateAndConfirm(dto *dto.PaymentConfirmDto) (rows int64, err error) {
	var customerId int64
	customerId, err = DecodeInt64(dto.Id)
	if err != nil {
		return rows, err
	}
	var path string
	if len(dto.Voucher) > 0 {
		dto.Voucher = strings.Split(dto.Voucher, "base64,")[1]
		path, _ = PaymentSaveVoucher(dto)
	}
	accountIds, _ := biz.CustomerFindAccountIdsByCustomerId(customerId)
	payment := &model.Payment{
		CustomerId:      customerId,
		CreateId:        0,
		PayAmount:       dto.PayAmount,
		Note:            dto.Note,
		Finance:         dto.Finance,
		Voucher:         path,
		ClientAccountId: 0,
	}
	len := len(accountIds)
	if len > 0 {
		payment.ClientAccountId = accountIds[len-1]
	}
	rows, err = paymentDao.CreateAndConfirm(payment)
	PaymentSendMsg(payment, dto.Voucher)
	return
}
