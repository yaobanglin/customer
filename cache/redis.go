package cache

import (
	credis "customer/redis"
	"customer/utils"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
)

var redisCache *redis.Client

func NewRedisServcie() ICacheService {
	return &redisServcie{}
}

type redisServcie struct {
}

func (s *redisServcie) GetString(key string) (string, error) {
	cmd := redisCache.Get(redisCache.Context(), key)
	if cmd.Err() != redis.Nil {
		return strings.ReplaceAll(cmd.Val(), "\"", ""), nil
	}
	return "", cmd.Err()
}

func (s *redisServcie) GetInt(key string) (int, error) {
	cmd := redisCache.Get(redisCache.Context(), key)
	if cmd.Err() != redis.Nil {
		return cmd.Int()
	}
	return 0, cmd.Err()
}

func (s *redisServcie) GetInt64(key string) (int64, error) {
	cmd := redisCache.Get(redisCache.Context(), key)
	if cmd.Err() != redis.Nil {
		return cmd.Int64()
	}
	return 0, cmd.Err()
}

func (s *redisServcie) Get(key string, v any) error {
	cmd := redisCache.Get(redisCache.Context(), key)
	err := cmd.Err()
	if err == nil {
		if len(cmd.Val()) == 0 || cmd.Val() == "null" {
			return nil
		}
		err = json.Unmarshal([]byte(cmd.Val()), &v)
	}
	return err
}

func (s *redisServcie) Set(key string, val interface{}, sec int32) error {

	valstr := ""
	if val != nil {
		b, err := json.Marshal(val)
		if err != nil {
			return err
		}
		valstr = string(b)
	}
	expiration := time.Second * time.Duration(sec+rand.Int31n(10))
	return redisCache.Set(redisCache.Context(), key, valstr, expiration).Err()
}

func (s *redisServcie) Del(key ...string) error {
	return redisCache.Del(redisCache.Context(), key...).Err()
}

func init() {
	redisCache = credis.NewRedisClient()
}

var cache = NewRedisServcie()

func Get[T any](key string, new func() (*T, int32)) (*T, error) {
	var t *T
	err := cache.Get(key, &t)
	if err == nil {
		return t, err
	}
	if new != nil {
		var sec int32
		t, sec = new()
		cache.Set(key, t, sec)
	}
	return t, nil
}

func Gets[T any](key string, new func() ([]T, int32)) ([]T, error) {
	var t []T
	err := cache.Get(key, &t)
	if err == nil {
		return t, err
	}
	if new != nil {
		var sec int32
		t, sec = new()
		cache.Set(key, t, sec)
	}
	return t, nil
}
func GenerateKey(keys ...interface{}) string {
	key := utils.EnvString("REDIS_KEY_PREFIX", "wx:robot:sys")
	for _, v := range keys {
		key += fmt.Sprintf(":%v", v)
	}
	if key[0] == ':' {
		return key[1:]
	}
	return key
}

func GetString(key string, def string) string {
	val, err := cache.GetString(key)
	if err != nil || len(val) == 0 {
		return def
	}
	return val
}

func GetInt(key string, def int) int {
	val, err := cache.GetInt(key)
	if err != nil {
		return def
	}
	return val
}

func GetInt64(key string, def int64) int64 {
	val, err := cache.GetInt64(key)
	if err != nil {
		return def
	}
	return val
}

func Set(key string, val interface{}, sec int32) error {
	return cache.Set(key, val, sec)
}

func Del(key ...string) error {
	return cache.Del(key...)
}
