package utils

func EOREncode(datas []byte, key []byte) {
	ki := 0
	for di, b := range datas {
		datas[di] = b ^ key[ki]
		if ki++; ki >= len(key) {
			ki = 0
		}
	}
}
