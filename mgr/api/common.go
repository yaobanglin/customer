package api

import (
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
