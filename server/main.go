package main

import (
	_ "customer/server/timer"
	"customer/server/websocket"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jander/golog/logger"
)

func main() {
	logger.Console.SetOutput(os.Stdout)
	r := gin.Default()
	r.GET("/api/wxrobot/client", websocket.WXChatHandler)
	// q := queue.NewRedisQueue("push:test11")
	// q.Subscribe(func(b []byte) {
	// 	logger.Info(b)
	// })
	r.Run(":80")
}
