package labels

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

func DecodeSize(data string, index int) (int, int) {
	b := data[index]
	index++
	if b == 255 {
		return 0, 0
	}
	return int(b), index
}

func DecodeString(data string, index int) (string, int) {
	var size int
	size, index = DecodeSize(data, index)
	return data[index : index+size], index + size
}

func EncodeStringToBase128(s string) ([]byte, error) {
	num, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("cannot parse %q to number string", s)
	}
	buf := make([]byte, binary.MaxVarintLen64)
	bytesWritten := binary.PutUvarint(buf, num)
	return buf[:bytesWritten], nil
}
