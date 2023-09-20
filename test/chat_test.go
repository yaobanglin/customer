package main

import (
	"customer/model"
	"customer/server/chat"
	"customer/server/dao"
	"math/rand"
	"regexp"
	"strings"
	"testing"
)

func GenerateIntA() chan int64 {
	ch := make(chan int64, 10)
	go func() {
		for {
			ch <- rand.Int63()
		}
	}()
	return ch
}

func TestAdd(t *testing.T) {
	chat := chat.ChatMsg{
		Id:      <-GenerateIntA(),
		Sender:  "yaobanglin",
		From:    "34586886972@chatroom",
		Content: "+香草 100*4.1122",
	}
	t.Log(chat.Execute())
	chat.Content = "/show"
	t.Log(chat.Execute())
}

func TestHelp(t *testing.T) {
	chat := chat.ChatMsg{
		Id:      <-GenerateIntA(),
		Sender:  "yaobanglin",
		From:    "34586886972@chatroom",
		Content: "/help",
	}
	t.Log(chat.Execute())
}

func TestPayment(t *testing.T) {
	paymentId := int64(9)
	customerId := int64(124)
	t.Log(dao.GetPaymentDao().Receiving(paymentId, "admin"))
	t.Log(dao.GetPaymentDao().PayConfirmAmount(&model.Payment{
		Id:         paymentId,
		CustomerId: customerId,
		PayAmount:  5000,
		Note:       "xxxx",
	}))
}

func TestXXX(t *testing.T) {
	// reg := regexp.MustCompile(`^/setgroup\s+(([0-4]{1})|([0-4]{1})\s+([0-9]+))$`)

	reg := regexp.MustCompile(`^/setgroup\s+([0-4]{1})(\D*|\s+[0-9]+)$`)
	r := reg.FindAllStringSubmatch("/setgroup 1 ", -1)
	t.Log(r[0][1:], len(r[0]), r[0][1], r[0][2])
	r = reg.FindAllStringSubmatch("/setgroup 2 888", -1)
	t.Log(r[0][1:], len(r[0]), r[0][1], r[0][2])
	// t.Log(r, "len:", len(r[0]), "type:", r[0][1], "group:", r[0][2])
	// t.Log(r[0][2:])
	// r = reg.FindAllStringSubmatch("/setgroup 1 5", -1)
	// t.Log(r, "len:", len(r[0]), "type:", r[0][1], "group:", r[0][2])
	// t.Log(r[0][2:])

	// reg = regexp.MustCompile(`^(\+|\-)([\S]*)\s*([\d]*)\*([0-9]+\.[0-9]{1,4}|[0-9]+\.*[0-9]*)`)
	// reg = regexp.MustCompile(`^(\+|\-)([\S]*)\s*([\d]*)\*([0-9]+\.*[0-9]{0,4})`)
	reg = regexp.MustCompile(`^(\+|\-)([\S]*)\s+([\d]*)\*([0-9]+\.[0-9]{1,4}|[0-9]+\.*[0-9]*)`)
	r = reg.FindAllStringSubmatch("+ 10*5.6", -1)
	t.Log(strings.Join(r[0], "|"), len(r[0]))
	r = reg.FindAllStringSubmatch("+ 10*5.6", -1)
	t.Log(strings.Join(r[0], "|"), len(r[0]))
	r = reg.FindAllStringSubmatch("+ae 10*5.6", -1)
	t.Log(strings.Join(r[0], "|"), len(r[0]))
	r = reg.FindAllStringSubmatch("+ae 10*11", -1)
	t.Log(strings.Join(r[0], "|"), len(r[0]))
	r = reg.FindAllStringSubmatch("+j 15*4..6", -1)
	t.Log(strings.Join(r[0], "|"), len(r[0]))
	r = reg.FindAllStringSubmatch("+j 5*5", -1)
	t.Log(strings.Join(r[0], "|"), len(r[0]))
	r = reg.FindAllStringSubmatch("+it33 15*4.5", -1)
	t.Log(strings.Join(r[0], "|"), len(r[0]))
	// t.Log(strconv.ParseFloat("4..", 10))

}
