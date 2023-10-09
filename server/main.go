package main

import (
	_ "customer/server/log"
	"customer/server/websocket"
	"math/rand"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jander/golog/logger"
)

func main() {
	logger.Console.SetOutput(os.Stdout)
	rand.Seed(time.Now().Unix())
	r := gin.Default()
	r.GET("/api/wxrobot/client", websocket.WXChatHandler)
	// q := queue.NewRedisQueue("push:test11")
	// q.Subscribe(func(b []byte) {
	// 	logger.Info(b)
	// })
	r.Run(":80")
}
