package main

import (
	"customer/server/chat"
	"math/rand"
	"regexp"
	"strings"
	"testing"
)

func GenerateIntA() chan uint64 {
	ch := make(chan uint64, 10)
	go func() {
		for {
			ch <- uint64(rand.Int63())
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
	reg := regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9\s\-]{10,})\s+([\d]+\.*[\d]*[A-Z\-a-z]+)\s+#([0-9a-zA-Z]{6})$`)
	r := reg.FindAllStringSubmatch(str, -1)
	t.Log(strings.Join(r[0][1:], ","))

	arr := strings.Split(strs, "\n")
	for _, str = range arr {
		r = reg.FindAllStringSubmatch(strings.TrimSpace(str), -1)
		t.Log(strings.Join(r[0][1:], ","))
	}
}

func TestXxx2(t *testing.T) {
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
	reg := regexp.MustCompile(`([a-zA-Z0-9][a-zA-Z0-9\s\-\\n]{10,})\s+([\d]+\.*[\d]*[A-Z\-a-z]+)\s+#([0-9a-zA-Z]{6})`)
	r := reg.FindAllStringSubmatch(strs, -1)
	for _, v := range r {
		t.Log(strings.Join(v[1:], ","))
	}
	strs = `XR27PMX2R8LZR87M 50AUD #5CR9FG
X5PK9P3NC8VWC2Z5 50AUD #5CR9J3
X2XYXMRGZYK8DZXZ 50AUD #5CR9KC`
	r = reg.FindAllStringSubmatch(strs, -1)
	t.Log(len(r))
	for _, v := range r {
		t.Log(strings.Join(v[1:], ","))
	}
	strs = `XV6GX8Q46983Z2G8
X4WYDWFNMT6X7XVZ
XMDJQV8HV5XH7G2Y
XD9KV7YZ32NWC7HY
X59GF875FG2PWHVZ
XK2D8WC2GZCTLPQT
X8YJZWNX7PG8CKHW
XFP8C2J8Z9Q528RX
XRGW8V2YFMW24QG6
X6Y8Q62C9VG8TV23
X7DG6HM5FVJKFQGQ
X86JVJYQPXFDJLW6
XWP9YW4HXYR8ZT5W
XLHGN3TCTNLCVX69
X2PHQCP83JQY4Y9R
X378HJWR9D32L9T4
XQG2N2J54Q9FXH8P
XK46YDJ7YGCQ2PQP
X3Q6R76C4GHTW3X8
XZTM45LFW8Y35KGT 2000TRY #5CRF7J`
	r = reg.FindAllStringSubmatch(strs, -1)
	t.Log(len(r))
	for _, v := range r {
		t.Log(strings.Join(v[1:], ","))
	}
}

func TestXxx3(t *testing.T) {
	regexps := []string{
		`^[\+]`,
		`^[\-]`,
		`^[\/]`,
		`^([a-zA-Z0-9\s\-\\n]{10,})\s+([\d]+\.*[\d]*[A-Z\-a-z]+)\s+#([0-9a-zA-Z]{6})`,
	}
	strs := []string{
		"+ 10*5.6#000",
		"10*5.6#000",
		"+ 10*5.6#111111",
		"- 10*5.6#000",
		"- 10*5.6#111111",
		"/show",
		"XR27PMX2R8LZR87M 50AUD #5CR9FG",
		`XR27PMX2R8LZR87M 50AUD #5CR9FG
X5PK9P3NC8VWC2Z5 50AUD #5CR9J3
X2XYXMRGZYK8DZXZ 50AUD #5CR9KC`, `XV6GX8Q46983Z2G8
X4WYDWFNMT6X7XVZ
XMDJQV8HV5XH7G2Y
XD9KV7YZ32NWC7HY
X59GF875FG2PWHVZ
XK2D8WC2GZCTLPQT
X8YJZWNX7PG8CKHW
XFP8C2J8Z9Q528RX
XRGW8V2YFMW24QG6
X6Y8Q62C9VG8TV23
X7DG6HM5FVJKFQGQ
X86JVJYQPXFDJLW6
XWP9YW4HXYR8ZT5W
XLHGN3TCTNLCVX69
X2PHQCP83JQY4Y9R
X378HJWR9D32L9T4
XQG2N2J54Q9FXH8P
XK46YDJ7YGCQ2PQP
X3Q6R76C4GHTW3X8
XZTM45LFW8Y35KGT 2000TRY #5CRF7J`,
	}
	for _, it := range strs {
		for _, reg := range regexps {
			r := regexp.MustCompile(reg)
			ret := r.FindAllStringSubmatch(it, -1)
			if len(ret) > 0 {
				t.Log(it)
				break
			}
		}
	}
}
