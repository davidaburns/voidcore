package bytes

import "math/big"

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

func ToBigInt(bytes []byte) *big.Int {
	return big.NewInt(0).SetBytes(Reverse(bytes))
}

func BigIntToBytes(bigInt *big.Int, padding int) []byte {
	return Reverse(PadLeft(bigInt.Bytes(), padding))
}
