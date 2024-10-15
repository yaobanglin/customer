package message

import (
	"customer/utils"
	"errors"
	"fmt"
	"math"
	"runtime"
	"time"

	"github.com/jander/golog/logger"
	"google.golang.org/protobuf/proto"
)

func BuilderWebSocketConnectToken(mac []byte, _type int32, pid int32) (bytes []byte, err error) {
	return BuilderWebSocketToken(mac, "", "connect", _type, pid)
}

func BuilderWebSocketInitToken(mac []byte, account string, _type int32, pid int32) (bytes []byte, err error) {
	return BuilderWebSocketToken(mac, account, "init", _type, pid)
}
func BuilderWebSocketToken(mac []byte, account string, method string, _type int32, pid int32) (bytes []byte, err error) {
	token := &Token{
		H:       int32(0xF001),
		Os:      runtime.GOOS,
		M:       mac,
		T:       _type,
		Time:    uint32(time.Now().Unix()),
		Pid:     pid,
		Account: account,
		Method:  method,
	}
	token.C = token.Time
	token.C, err = checksum(token)
	if err != nil {
		logger.Error("BuilderWebSocketMsg proto.Marshal", err)
		return
	}
	utils.EOREncode(token.M, uint32ToEORKey(token.C))
	bytes, err = proto.Marshal(token)
	if err != nil {
		logger.Error("BuilderWebSocketMsg proto.Marshal", err)
		return
	}
	return
}

func UnmarshalWebSocketToken(datas []byte) (t *Token, err error) {
	t = &Token{}
	err = proto.Unmarshal(datas, t)
	if err != nil {
		return
	}
	if t.H&0xF000 != 0xF000 {
		err = errors.New("bad token")
		return
	}
	if math.Abs(float64(time.Now().Unix()-int64(t.Time))) > 30 {
		err = errors.New(fmt.Sprintf("expire %d %d", time.Now().Unix(), t.Time))
		return
	}
	utils.EOREncode(t.M, uint32ToEORKey(t.C))
	crc := t.C
	t.C = t.Time
	t.C, err = checksum(t)
	if crc != t.C {
		err = errors.New("hash error")
		return
	}
	return
}
