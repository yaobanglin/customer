package api

import (
	"customer/dto"
	"customer/utils"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type pageReqeust struct {
	Page     int64 `json:"page"`
	PageSize int64 `json:"pageSize"`
}
type keywordReqeust struct {
	Keyword string `json:"keyword"`
}
type listReqeust struct {
	pageReqeust
	keywordReqeust
	Keyword1  string          `json:"keyword1"`
	Type      *int16          `json:"type"`
	Status    *int16          `json:"status"`
	StartDate *utils.JsonTime `json:"startDate"`
	EndDate   *utils.JsonTime `json:"endDate"`
	Group     string          `json:"group"`
}

func makeFindReportDto(c *gin.Context) (*dto.FindDto, error) {
	var request *listReqeust
	err := c.ShouldBind(&request)
	if err != nil {
		return nil, err
	}
	find := &dto.FindDto{
		Status:    request.Status,
		Keyword:   strings.TrimSpace(request.Keyword),
		StartTime: (*time.Time)(request.StartDate),
		EndTime:   (*time.Time)(request.EndDate),
		Page:      request.Page,
		PageSize:  request.PageSize,
		Type:      request.Type,
		Group:     strings.TrimSpace(request.Group),
		Keyword1:  strings.TrimSpace(request.Keyword1),
	}
	find.Language = c.GetHeader("Accept-Language")
	return find, nil
}

func limitStartTime(dto *dto.FindDto) {
	startTime := time.Now().AddDate(0, -1, 0)
	startTime = time.Date(startTime.Year(), startTime.Month(), startTime.Day(),
		0, 0, 0, 0, startTime.Location())
	if dto.StartTime == nil {
		dto.StartTime = &startTime
	} else if startTime.After(*dto.StartTime) {
		dto.StartTime = &startTime
	}
}

type paymentConfirmReq struct {
	Id        string  `json:"id" binding:"required,min=6"`
	PayAmount float64 `json:"payAmount"`
	Voucher   string  `json:"voucher"`
	Note      string  `json:"note"`
}

type idReq struct {
	Id string `json:"id" binding:"required,min=6"`
}

type waiterCreateOrUp struct {
	UniqueId string `json:"uniqueId" binding:"required,min=6"`
	Name     string `json:"name"`
	Status   int16  `json:"status"`
	Type     int16  `json:"type"`
}

type customerUpdateReq struct {
	// Id     string `json:"id" binding:"required,min=6"`
	Status int16  `json:"status"`
	Type   int16  `json:"type"`
	Group  string `json:"group"`
	Name   string `json:"name"`
}

type pushMsgReq struct {
	Note string `json:"msg"`
}

type clientAccountUpdateReq struct {
	Name     string `json:"name" binding:"required,min=3"`
	Status   int16  `json:"status"`
	Type     int16  `json:"type"`
	ClientId int64  `json:"clientId"`
	GroupId  int64  `json:"groupId"`
}

type clientAccountCreateReq struct {
	clientAccountUpdateReq
	UniqueId string `json:"uniqueId" binding:"required,min=6"`
}

type clientAuthUpdateReq struct {
	Name   string `json:"name" binding:"required,min=3"`
	Status int16  `json:"status"`
	Type   int16  `json:"type"`
}

type clientAuthCreateReq struct {
	clientAuthUpdateReq
	UniqueId string `json:"uniqueId" binding:"required,min=17"`
}
