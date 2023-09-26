package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func getUserId(c *gin.Context) int64 {
	v, ok := c.Get(AuthInfo)
	if ok {
		return v.(*AccountInfo).Uid
	}
	return 0
}

func getUsername(c *gin.Context) string {
	v, ok := c.Get(AuthInfo)
	if ok {
		return v.(*AccountInfo).Username
	}
	return ""
}

func shouldBind(c *gin.Context, obj any) bool {
	err := c.ShouldBind(obj)
	if err != nil {
		respError(c, http.StatusBadRequest, err.Error())
		return false
	}
	return true
}
