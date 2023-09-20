package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

const (
	AuthInfo = "AuthInfo"
)

type AccountInfo struct {
	Uid      int64  `json:"uid"`
	Username string `json:"username"`
	Role     int32  `json:"_"`
}

type AccountToken struct {
	*AccountInfo
	jwt.RegisteredClaims
}

var TokenKey = []byte("XMH5JDT9RDTJ8GPGXQ7GNYVRVTNGYRM3")
var TokenExpires = 86400 * 1

func NewToken(a *AccountInfo) *jwt.Token {
	ms := AccountToken{
		AccountInfo: &AccountInfo{
			Uid:      a.Uid,
			Username: a.Username,
			Role:     a.Role,
		},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: &jwt.NumericDate{
				Time: time.Now().Add(time.Second * time.Duration(TokenExpires)),
			},
			IssuedAt: &jwt.NumericDate{
				Time: time.Now(),
			},
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, &ms)
}

func NewTokenString(a *AccountInfo) (string, error) {
	token := NewToken(a)
	return token.SignedString(TokenKey)
}

func ParseToken(token string) (info *AccountInfo, expAt int, err error) {
	claims, err := jwt.ParseWithClaims(token, &AccountToken{}, func(token *jwt.Token) (interface{}, error) {
		return TokenKey, nil
	})
	if err != nil {
		return
	}
	accountToken := claims.Claims.(*AccountToken)
	info = accountToken.AccountInfo
	expAt = accountToken.ExpiresAt.Second()
	return
}

func TokenMiddleware(c *gin.Context) {
	token := c.GetHeader("x-Token")
	token = strings.TrimSpace(token)
	msg := "Login has expired"
	parts := strings.Split(token, ".")
	if len(parts) >= 3 {
		tokenInfo, expAt, err := ParseToken(token)
		if err == nil {
			c.Set(AuthInfo, tokenInfo)
			c.Set("AuthExp", expAt)
			c.Next()
			return
		}
		//  else {
		// 	msg = "Login has expired"
		// }
	}
	respError(c, http.StatusUnauthorized, msg)
	// c.JSON(http.StatusUnauthorized, server.RespFail(http.StatusUnauthorized, msg))
	c.Abort()
}
