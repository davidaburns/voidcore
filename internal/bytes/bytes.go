package bytes

import "crypto/rand"

func PadLeft(bytes []byte, length int) []byte {
	n := len(bytes)
	if n >= length {
		return bytes
	}

	ret := make([]byte, length)
	copy(ret[length-n:], bytes)

	return ret
}

func PadRight(bytes []byte, length int) []byte {
	n := len(bytes)
	if n >= length {
		return bytes
	}

	ret := make([]byte, length)
	copy(ret, bytes)

	return ret
}

func Reverse(bytes []byte) []byte {
	n := len(bytes)
	ret := make([]byte, n)

	for i := range n {
		ret[i] = bytes[n-i-1]
	}

	return ret
}

func GenerateRandom(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}

	return b, nil
}
