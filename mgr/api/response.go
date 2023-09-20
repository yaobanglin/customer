package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type resp struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func newResp(status int, msg string, data interface{}) *resp {
	return &resp{
		Status:  status,
		Message: msg,
		Data:    data,
	}
}

func newRespOk(data interface{}) *resp {
	return &resp{
		Status:  http.StatusOK,
		Message: "OK",
		Data:    data,
	}
}

func respError(c *gin.Context, status int, msg string) {
	c.JSON(status, newResp(status, msg, nil))
}

func respOk(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, newRespOk(data))
}
