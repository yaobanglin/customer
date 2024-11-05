package main

import (
	"context"
	_ "customer/dao"
	"customer/dto"
	"customer/message"
	"customer/mgr/biz"
	"customer/mgr/vo"
	"customer/model"
	"customer/queue"
	serverbiz "customer/server/biz"
	"customer/transfer"
	"customer/utils"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v8"
	"github.com/haming123/wego/worm"
	"github.com/xuri/excelize/v2"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func TestFindCustomer(t *testing.T) {
	t.Log(biz.CustomerList(&dto.FindDto{}))
}
func TestFindWaitAndReceiving(t *testing.T) {
	t.Log(biz.FindWaitAndReceiving("admin", ""))
}

func TestPaymentList(t *testing.T) {
	status := int16(model.PaymentComplete)
	resp, err := biz.PaymentList(&dto.FindDto{
		Status: &status,
	})
	t.Log(err)
	bytes, _ := json.Marshal(resp)
	t.Log(string(bytes))
}

func TestSalesOrderList(t *testing.T) {
	status := model.SalesOrderNotSettled
	resp, err := biz.SalesOrderList(&dto.FindDto{
		Status: &status,
	})
	t.Log(err)
	bytes, _ := json.Marshal(resp)
	t.Log(string(bytes))
}

type MsgTest struct {
	MsgId string `json:"msgid"`
}

func TestX(t *testing.T) {
	str := `{"msgid":"11111111111"}`
	var msg *MsgTest
	err := json.Unmarshal([]byte(str), &msg)
	t.Log(err)
	t.Log(msg.MsgId)
	// records := make([]vo.PaymentVo, 10)
}

func TestExcel(t *testing.T) {
	excel := excelize.NewFile()
	_ = excel.SetSheetRow("Sheet1", "A1", vo.SalesOrderVo_Header)
	status := int16(model.SalesOrderSettled)
	resp, _ := biz.SalesOrderList(&dto.FindDto{
		Status: &status,
	})
	t.Log(resp.Total, len(resp.Records))
	for key, item := range resp.Records {
		axis := fmt.Sprintf("A%d", key+2)
		// 利用断言，转换类型
		// tmp, _ := item.([]interface{})
		_ = excel.SetSheetRow("Sheet1", axis, item.ToExcelRow())
	}
	if err := excel.SaveAs("line.xlsx"); err != nil {
		t.Error(err)
		return
	}
}

var mutex = &sync.RWMutex{}

func TestLock(t *testing.T) {
	t.Log("main", mutex.TryLock())
	t.Log("main lock1", mutex.TryLock())
	go func() {
		t.Log("go", mutex.TryLock())
		t.Log("go1", mutex.TryLock())
	}()
	time.Sleep(10 * time.Second)
	mutex.Unlock()
}

var JsonTimeFMT = "2/1/2006 15:04:05"

//	func switchType(group string) int16 {
//		group = strings.TrimSpace(group)
//		v, _ := strconv.ParseInt(group, 10, 64)
//		switch v {
//		case 22:
//			return model.CustomerTypeSell
//		case 11, 33:
//			return model.CustomerTypeBuy
//		}
//		return 0
//	}
func TestExcel1(t *testing.T) {
	bytes, err := os.ReadFile("/Users/banglin.yao/Desktop/users.json")
	if err != nil {
		t.Error(err)
		return
	}
	var data *records
	err = json.Unmarshal(bytes, &data)
	if err != nil {
		t.Error(err)
		return
	}
	transformer := simplifiedchinese.GBK.NewDecoder()
	// for _, it := range data.Records {
	for i := len(data.Records) - 1; i >= 0; i = i - 1 {
		it := data.Records[i]
		// if strings.EqualFold(it.Payment, "0") {
		// 	if !strings.Contains(it.Lasttime, "/8/2023") &&
		// 		!strings.Contains(it.Lasttime, "/9/2023") {
		// 		continue
		// 	}
		// }
		_type := switchType(it.Diygroup)
		if _type == 0 {
			continue
		}
		if len(it.Wxname) > 0 {
			bytes, err := base64.StdEncoding.DecodeString(it.Wxname)
			if err == nil {
				bytes, _, err = transform.Bytes(transformer, bytes)
				if err == nil {
					it.Wxname = string(bytes)
				}
			}
		}
		amount, err := strconv.ParseFloat(it.Payment, 10)
		if err != nil {
			t.Error(err)
			break
		}
		it.Payment = utils.FormatFloat(amount)
		amount, err = strconv.ParseFloat(it.Payment, 10)
		if err != nil {
			t.Error(err)
			break
		}
		m := serverbiz.CustomerFindByUniqueId(it.Wxid)
		if m == nil {
			m = &model.Customer{
				UniqueId:        it.Wxid,
				Name:            it.Wxname,
				Type:            switchType(it.Diygroup),
				Group:           fmt.Sprintf("%d", switchType(it.Diygroup)),
				ClientAccountId: 10001,
			}
			_, err = serverbiz.CustomerCreate(m, amount)
			if err != nil {
				t.Error(err)
				break
			}
		} else {
			serverbiz.CustomerUpName(it.Wxname, it.Wxid)
			_, err = worm.Model(&model.CustomerAmount{
				Amount: amount,
			}).ID(m.Id).OmitALL().AddField("amount").Update()
			serverbiz.CustomerUpStatus(model.CustomerStatusOn, m.Id)
			if err != nil {
				t.Error(err)
				break
			}
		}

	}

}

func TestXX1(t *testing.T) {
	v := model.ClientAccount{
		Id:       1000,
		UniqueId: "yaobanglin",
		Name:     "180",
		ClientId: 6,
		Type:     1,
		Status:   1,
		Created:  time.Now(),
		Updated:  time.Now(),
	}
	bytes, err := json.Marshal(v)
	t.Log(string(bytes), err)
	var v1 *model.ClientAccount
	err = json.Unmarshal(bytes, &v1)
	t.Log(v1, err)
}

func TestRedis(t *testing.T) {
	ctx := context.Background()
	client := redis.NewClient(&redis.Options{
		Addr:     "192.168.64.3:6379",
		Password: "",
		DB:       0,
	})
	sub := client.Subscribe(ctx, "msg")
	_, err := sub.Receive(ctx)
	if err != nil {
		t.Error(err)
		return
	}
	go func() {
		for msg := range sub.Channel() {
			// t.Log(msg.Channel, msg.Pattern, msg.Payload)
			bytes := []byte(msg.Payload)
			msg1, err1 := message.UnmarshalWebSocketPacket(bytes)
			if err1 != nil {
				t.Error(err)
			}
			t.Log(msg1.Type, string(msg1.D))
		}
	}()
	sql := fmt.Sprintf(`{"sql":"DELETE FROM MSG WHERE CreateTime < %d"}`, time.Now().AddDate(0, 0, 0).Unix())
	bytes, _ := message.BuilderWebSocketPacket(message.MsgClearType, []byte(sql))
	err = client.Publish(ctx, "msg", bytes).Err()
	if err != nil {
		t.Error(err)
		return
	}
	client.Del(ctx, "test")
	cmd := client.Get(ctx, "test")
	t.Log("1", "val:", cmd.Val(), "err:", cmd.Err() == nil)
	client.Set(ctx, "test", nil, 60*time.Second)
	cmd = client.Get(ctx, "test")
	t.Log("2", "val:", cmd.Val(), "err:", cmd.Err() == nil)

	client.Set(ctx, "test", "1111", 60*time.Second)
	cmd = client.Get(ctx, "test")
	t.Log("2", "val:", cmd.Val(), "err:", cmd.Err() == nil)

	// time.Sleep(10 * time.Second)

	queue1 := queue.NewDelayQueue("example-queue", client, func(payload string) bool {
		t.Log(time.Now().Unix(), payload)
		return true
	}).WithConcurrent(4)
	go func() {
		for i := 0; i < 10; i++ {
			// SendDelayMsg 的参数为: 消息内容，延时时长，可选项
			// 与它类似的 SendScheduleMsg 可以在指定时间点投递消息
			err := queue1.SendDelayMsg(strconv.Itoa(int(time.Now().Unix())), time.Second*5, queue.WithRetryCount(3))
			if err != nil {
				panic(err)
			}
			time.Sleep(time.Second * 2)
		}
	}()

	// 启动消费协程
	// DelayQueue 可以在多台服务器上同时启动多个消费协程消费同一个队列，每条消息最多会被一个消费者拉取到
	done := queue1.StartConsume()
	// 阻塞等待消费协程退出。在 StartConsume 和 <-done 中间可以做点别的事情，比如整个 http.ListenAndServe 啥的
	<-done
}

func TestRedisLock(t *testing.T) {
	client := redis.NewClient(&redis.Options{
		Addr:     "192.168.64.3:6379",
		Password: "",
		DB:       0,
	})
	pool := goredis.NewPool(client)
	rs := redsync.New(pool)

	go func() {
		mutex := rs.NewMutex("test-redsync", redsync.WithExpiry(10*time.Second))
		t.Log(mutex.Lock())
		t.Log("LOCK")
		time.Sleep(5 * time.Second)
		t.Log(mutex.Unlock())
		t.Log("Unlock")
	}()
	go func() {
		mutex := rs.NewMutex("test-redsync")
		t.Log(mutex.Lock())
		t.Log("LOCK1")
		time.Sleep(5 * time.Second)
		t.Log(mutex.Unlock())
		t.Log("Unlock1")
	}()
	time.Sleep(20 * time.Second)
}

func TestXxx(t *testing.T) {
	// dao := dao.BaseDao[model.ClientAccount]{}
	// t.Log(dao.FindById(3))
}

func TestPushClientMsg(t *testing.T) {
	sendData := map[string]string{
		"wxid": "34586886972@chatroom",
		// "wxid": "19388042421@chatroom",
	}
	transfer.PublishClientMsg(transfer.NewClientMsg([]int64{3}, message.FindFriendType, sendData))
}
