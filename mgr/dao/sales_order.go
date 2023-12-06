package dao

import (
	"customer/dao"
	"customer/dto"
	"customer/model"
	"regexp"
	"strings"

	"github.com/haming123/wego/worm"
)

type SalesOrderDao struct {
	// dao.BaseDao[model.SalesOrder]
}

func (s *SalesOrderDao) Find(f *dto.FindDto) (count int64, models []model.SalesOrder, err error) {
	if len(f.Keyword) > 0 {
		f.CustomerIds, err = customerDao.findIdsByKeyword(f.Keyword)
		if err != nil || len(f.CustomerIds) == 0 {
			return
		}
	}
	where := dao.FindReportDtoMakeWhere(f)
	if len(f.Keyword1) > 0 {
		where.And(" confirm_no = ? ", f.Keyword1)
	}
	return dao.FindWhere[model.SalesOrder](where, f.Page, f.PageSize, f.Order, model.SalesOrderTableName)
}

func (s *SalesOrderDao) ProcessData() {
	where := worm.SQLW("").And("create_time > ?", "2023-11-23 10:00:00").And("confirm_no is null")
	salesOrders := []model.SalesOrder{}

	worm.Table(model.SalesOrderTableName).SetWhere(where).Select("*").FindModel(&salesOrders)
	for _, salesOrder := range salesOrders {
		s.processDataConfirmNo(&salesOrder)

	}
}

func (s *SalesOrderDao) processDataConfirmNo(ent *model.SalesOrder) {
	msg := model.ClientAccountMsg{}
	ok, err := worm.Model(&msg).And("msg_id = ?", ent.OrderNo).Get(&msg)
	if !ok || err != nil {
		return
	}
	reg := regexp.MustCompile(`^(\+|\-)([\S]*)\s+([\d]*)\*([0-9]+\.[0-9]{1,5}|[0-9]+\.*[0-9]*)#([0-9a-zA-Z]{6}|000)`)
	result := reg.FindAllStringSubmatch(strings.TrimSpace(msg.Content), -1)
	if len(result) == 0 || len(result[0]) < 5 {
		return
	}
	ent.ConfirmNo = result[0][1:][4]
	worm.Model(ent).Where("id = ?", ent.Id).OmitALL().
		AddField("confirm_no").Update()
}
