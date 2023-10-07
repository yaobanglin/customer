package queue

import (
	"customer/cache"
	"customer/message"
	"customer/redis"
	"customer/utils"
	"encoding/json"

	redisV8 "github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/jander/golog/logger"
)

var client = redis.NewRedisClient()
var clientMsgQueue = NewRedisQueue("push:client:msg")

func PublishClient(accountIds []int64, data interface{}) {
	if len(accountIds) == 0 || data == nil {
		return
	}
	msg := &EventMsg{
		AccountIds: accountIds,
	}
	switch data.(type) {
	case []byte:
		msg.Data = data.([]byte)
	case *message.SendChatMessage:
		msg.Data, _ = message.BuilderWebSocketPacket(message.ChatType, data)
	}
	clientMsgQueue.Publish(msg)
}

func PublishClientEventMsg(event *EventMsg) {
	if event == nil || len(event.AccountIds) == 0 || event.Data == nil {
		return
	}
	clientMsgQueue.Publish(event)
}

func SubscribeClientMsg(f func(*EventMsg)) {
	clientMsgQueue.Subscribe(func(data []byte) {
		var eventMsg *EventMsg
		err := json.Unmarshal(data, &eventMsg)
		if err != nil {
			logger.Error("SubscribeClientMsg->Unmarshal", err)
		}
		if f != nil {
			f(eventMsg)
		}
	})
}

type Queue[T any] interface {
	Publish(msg any)
	Subscribe(f func(T))
}

type RedisQueue struct {
	Queue[[]byte]
	stream   string
	consumer string
}

func NewRedisQueue(stream string) Queue[[]byte] {
	return &RedisQueue{
		stream:   cache.GenerateKey("stream", stream),
		consumer: uuid.Must(uuid.NewRandom()).String(),
	}
}

func (q *RedisQueue) Publish(msg any) {
	if msg == nil {
		return
	}
	switch msg.(type) {
	case []byte, string:
		q.publish(msg)
	case interface{}:
		bytes, err := json.Marshal(msg)
		if err != nil {
			logger.Error("Publish->Marshal", q.stream, err)
			return
		}
		q.publish(bytes)
	}
}
func (q *RedisQueue) Subscribe(f func(data []byte)) {
	if f == nil {
		return
	}
	if v, _ := client.Exists(client.Context(), q.stream).Result(); v == 0 {
		q.publishCreate()
	}
	err := client.XGroupCreate(client.Context(), q.stream, q.group(), "0").Err()
	if err != nil {
		logger.Error("Subscribe->XGroupCreate", err)
	}
	q.subscribe(f)
}
func (q *RedisQueue) publish(data any) {
	value := map[string]interface{}{}
	if data != nil {
		value["data"] = data
	} else {
		value["create"] = 1
	}
	err := client.XAdd(client.Context(), &redisV8.XAddArgs{
		Stream:       q.stream,
		MaxLen:       2000,
		MaxLenApprox: 0,
		ID:           "",
		Values:       value,
	}).Err()
	if err != nil {
		logger.Error("publish", err)
	}
}

func (q *RedisQueue) pollStreams(stremas []redisV8.XStream, f func(data []byte)) {
	for _, it := range stremas {
		q.pollStreamMessages(&it, f)
	}
}

func (q *RedisQueue) pollStreamMessage(message *redisV8.XMessage, f func(data []byte)) {
	defer utils.RecoverListen("pollStreamMessage")
	data, ok := message.Values["data"]
	if ok {
		switch v := data.(type) {
		case string:
			f([]byte(v))
		case []byte:
			f(v)
		}
	}
	err := client.XAck(client.Context(), q.stream, q.group(), message.ID).Err()
	if err != nil {
		logger.Error("Subscribe->XAck", err)
	}
}

func (q *RedisQueue) pollStreamMessages(stream *redisV8.XStream, f func(data []byte)) {
	for _, it := range stream.Messages {
		q.pollStreamMessage(&it, f)
	}
}

func (q *RedisQueue) publishCreate() {
	q.publish(nil)
}

func (q *RedisQueue) subscribe(f func(data []byte)) {
	for {
		stremas, err := client.XReadGroup(client.Context(), &redisV8.XReadGroupArgs{
			Group:    q.group(),
			Consumer: q.consumer,
			Streams:  []string{q.stream, ">"},
			Count:    1,
			Block:    0,
			NoAck:    false,
		}).Result()
		if err != nil {
			logger.Error("Subscribe->XReadGroup", err)
		}
		q.pollStreams(stremas, f)
	}
}

func (q *RedisQueue) group() string {
	return q.stream + ":consumer:group"
}
