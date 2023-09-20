package bridge

/*
#include "bridge.h"
#include <stdlib.h>
*/
import (
	"C"
)
import (
	"encoding/json"
	"unsafe"

	"github.com/jander/golog/logger"
)

var gRespHandle func(_type int, data []byte)

func Init(respHandle func(_type int, data []byte)) {
	gRespHandle = respHandle
}

func Reqeust(event int, data interface{}) int {

	var bytes []byte
	if data != nil {
		switch v := data.(type) {
		case []byte:
			bytes = v
		default:
			var err error
			bytes, err = json.Marshal(data)
			if err != nil {
				logger.Error("bridge.reqeust.Marshal", err)
				return -1
			}
		}
	}
	// logger.Debug("bridge.reqeust", event, &data, len(data))
	var p unsafe.Pointer
	if len(bytes) > 0 {
		p = unsafe.Pointer(&bytes[0])
	}
	v := int(C.reqeust(C.int(event), p, C.int(len(bytes))))
	// logger.Debug("bridge.reqeust", event, &data, len(data), v)
	return v
}

//export resp
func resp(event C.int, _data *C.char, _len C.int) {
	var data []byte
	if _data != nil {
		data = C.GoBytes(unsafe.Pointer(_data), _len)
	} else {
		_len = C.int(0)
	}
	// logger.Debug("bridge response", int(event), &data, int(_len))
	gRespHandle(int(event), data)
}

func Test() {
	C.test()
}

func GetSelfAccount() string {
	return C.GoString(C.getSelfAccount())
}

func HasWXLogin() int32 {
	return int32(C.hasWXLogin())
}
