package cache

type ICacheService interface {
	Get(key string, v interface{}) error
	Set(key string, val interface{}, sec int32) error
	GetString(key string) (string, error)
	GetInt(key string) (int, error)
	GetInt64(key string) (int64, error)
	Del(key ...string) error
}
