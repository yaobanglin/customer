package message

import (
	"bytes"
	"compress/gzip"
	"customer/utils"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/jander/golog/logger"
	"google.golang.org/protobuf/proto"
)

func NewMessage(_type int32, data interface{}) (msg *Message, err error) {
	var buffer []byte
	if data != nil {
		switch v := data.(type) {
		case []byte:
			buffer = v
		case string:
			buffer = []byte(v)
		case proto.Message:
			buffer, err = proto.Marshal(v)
			if err != nil {
				logger.Error("BuilderWebSocketMsg proto.Marshal", err)
				return
			}
		default:
			buffer, err = json.Marshal(data)
			if err != nil {
				logger.Error("BuilderWebSocketMsg json.Marshal", err)
				return
			}
		}
	}
	msg = &Message{}
	msg.H = int32(0xF001)
	msg.Type = _type
	msg.T = uint32(time.Now().Unix())
	msg.D = buffer
	var reqId uuid.UUID
	reqId, err = uuid.NewRandom()
	if err == nil {
		msg.ReqId = reqId[:]
	}
	return
}

func BuilderWebSocketPacket(_type int32, data interface{}) (buffer []byte, err error) {
	var msg *Message
	msg, err = NewMessage(_type, data)
	if len(msg.D) >= 1024*50 {
		msg.H = msg.H | 0x100
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		_, err = zw.Write(msg.D)
		if err != nil {
			logger.Error("BuilderWebSocketMsg zip Write", err)
			return
		}
		err = zw.Close()
		if err != nil {
			logger.Error("BuilderWebSocketMsg zip Close", err)
			return
		}
		msg.D = buf.Bytes()
	}
	msg.C = msg.T
	msg.C, err = checksum(msg)
	if err != nil {
		logger.Error("BuilderWebSocketMsg checksum", err)
		return
	}
	if len(msg.D) > 0 {
		utils.EOREncode(msg.D, uint32ToEORKey(msg.C))
	}
	buffer, err = proto.Marshal(msg)
	if err != nil {
		logger.Error("BuilderWebSocketMsg proto.Marshal", err)
		return
	}
	return
}

func UnmarshalWebSocketPacket(datas []byte) (*Message, error) {
	var msg Message
	err := proto.Unmarshal(datas, &msg)
	if err != nil {
		return nil, err
	}
	if msg.H&0xF000 != 0xF000 {
		err = errors.New("bad packet")
		return nil, err
	}
	if len(msg.D) > 0 {
		utils.EOREncode(msg.D, uint32ToEORKey(msg.C))
	}

	crc := msg.C
	msg.C = msg.T
	msg.C, err = checksum(&msg)
	if crc != msg.C {
		return nil, errors.New("hash error")
	}

	if (msg.H & 0x100) == 0x100 {
		var zr *gzip.Reader
		zr, err = gzip.NewReader(bytes.NewReader(msg.D))
		if err != nil {
			return nil, err
		}
		msg.D, err = io.ReadAll(zr)
		if err != nil {
			return nil, err
		}
	}
	return &msg, nil
}
