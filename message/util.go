package message

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"

	"google.golang.org/protobuf/proto"
)

func checksum(t proto.Message) (uint32, error) {
	bytes, err := proto.Marshal(t)
	if err != nil {
		return 0, err
	}
	return crc32.ChecksumIEEE(bytes), nil
}

func uint32ToEORKey(key uint32) []byte {
	buffer := bytes.NewBuffer(nil)
	binary.Write(buffer, binary.BigEndian, key)
	binary.Write(buffer, binary.LittleEndian, key)
	return buffer.Bytes()
}
