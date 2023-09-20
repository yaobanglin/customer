package redis

import (
	"customer/utils"

	"github.com/go-redis/redis/v8"
	"github.com/jander/golog/logger"
)

func NewRedisClient() *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     utils.EnvString("REDIS_HOST", ""),
		DB:       utils.EnvInt("REDIS_DB", 0),
		Password: utils.EnvString("REDIS_PASSWORD", ""),
	})
	pong, err := client.Ping(client.Context()).Result()
	if err != nil {
		logger.Error("NewRedisClient redis", err)
	} else {
		logger.Info("NewRedisClient ", pong, " redis success.")
	}
	return client
}

// func GenerateKey(keys ...interface{}) string {
// 	key := utils.EnvString("REDIS_KEY_PREFIX", "")
// 	for _, v := range keys {
// 		key = fmt.Sprintf("%s:%v", key, v)
// 	}
// 	if key[0] == ':' {
// 		return key[1:]
// 	}
// 	return key
// }
