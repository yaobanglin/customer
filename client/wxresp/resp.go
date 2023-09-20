package wxresp

import (
	"customer/client/wxresp/handler"
	"customer/utils"

	"github.com/panjf2000/ants"
)

var routine_pool, _ = ants.NewPool(5)

func Handler(_type int, data []byte) {
	routine_pool.Submit(func() {
		defer utils.RecoverListen("wxresp->Handle")
		h, has := handler.Handlers()[_type]
		if has {
			h.Handler(_type, data)
		} else {
			handler.ForwardHandler(_type, data)
		}
	})
}
