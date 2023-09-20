package utils

import (
	"errors"
	"net"
)

func GetMac() (mac []byte, err error) {
	var interfaces []net.Interface
	interfaces, err = net.Interfaces()
	if err != nil {
		return
	}
	for _, inter := range interfaces {
		if len(inter.HardwareAddr) == 6 {
			mac = inter.HardwareAddr
			return
		}
	}
	err = errors.New("Not mac")
	return
}
