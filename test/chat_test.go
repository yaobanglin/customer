package main

import (
	"customer/server/chat"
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
	// paymentId := int64(9)
	// customerId := int64(124)
	// t.Log(dao.GetPaymentDao().Receiving(paymentId, "admin"))
	// t.Log(dao.GetPaymentDao().PayConfirmAmount(&model.Payment{
	// 	Id:         paymentId,
	// 	CustomerId: customerId,
	// 	PayAmount:  5000,
	// 	Note:       "xxxx",
	// }))
}

func TestXXX1(t *testing.T) {
	reg := regexp.MustCompile(`^(\+|\-)([\S]*)\s+([\d]*)\*([0-9]+\.[0-9]{1,5}|[0-9]+\.*[0-9]*)#([0-9a-zA-Z]{6}|000)`)
	r := reg.FindAllStringSubmatch("+ 10*5.6#000", -1)
	t.Log(strings.Join(r[0][1:], "|"), len(r[0]))
	r = reg.FindAllStringSubmatch("+sss 10*5.6#111111", -1)
	t.Log(strings.Join(r[0][1:], "|"), len(r[0]))
	r = reg.FindAllStringSubmatch("+sss 10*0.1#111111", -1)
	t.Log(strings.Join(r[0][1:], "|"), len(r[0]))
	r = reg.FindAllStringSubmatch("- 10*5.6#111111", -1)
	t.Log(strings.Join(r[0][1:], "|"), len(r[0]))
	r = reg.FindAllStringSubmatch("-sss 10*5.6#111111", -1)
	t.Log(strings.Join(r[0][1:], "|"), len(r[0]))
	r = reg.FindAllStringSubmatch("-sss 10*0.1#111111", -1)
	t.Log(strings.Join(r[0][1:], "|"), len(r[0]))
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

func TestXxx1(t *testing.T) {
	strs := `377935631576842 0432 8587 100USD #XX4V80
935171036621099  3506 100USD #XX4V80
6060104951088025109   791254 100USD #XX4V80
6217025218345525   92767947 100USD #XX4V80
4118103348568158    1031  201 100USD #XX4V80
6010425052805249  60472073 100USD #XX4V80
FCJE2-7RAAV-44K3N 100USD #XX4V80
X2QV5P9NHNVZKVTX 100USD #XX4V80
ESEW31XNCP16FKP2 100USD #XX4V80
49585732649532 100USD #XX4V80
6192974723501 100USD #XX4V80
6204299555695972   20842058 100USD #XX4V80
AQH2MYSR3KP79AN 100USD #XX4V80
5181550067126221 1026 155 100USD #XX4V80
KXQ22R67C2QFRQPGKHYX9YJ4Z 100USD #XX4V80
RIR7GU1C56N9NUKFA1 100USD #XX4V80`
	str := "XW53H4Q5CYJQDL8G 100USD #XX4V80"
	reg := regexp.MustCompile(`^([a-zA-Z0-9\s\-]{10,})\s+([\d]+\.*[\d]*[A-Z\-a-z]+)\s+#([0-9a-zA-Z]{6})$`)
	r := reg.FindAllStringSubmatch(str, -1)
	t.Log(strings.Join(r[0][1:], ","))

	arr := strings.Split(strs, "\n")
	for _, str = range arr {
		r = reg.FindAllStringSubmatch(strings.TrimSpace(str), -1)
		t.Log(strings.Join(r[0][1:], ","))
	}
}
