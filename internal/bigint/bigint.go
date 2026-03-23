package bigint

import (
	"math/big"

	"github.com/davidaaronburns/voidcore/internal/bytes"
)

func New() *big.Int {
	return new(big.Int)
}

func FromBytes(b []byte) *big.Int {
	return new(big.Int).SetBytes(b)
}

func FromBytesLE(b []byte) *big.Int {
	return new(big.Int).SetBytes(bytes.Reverse(b))
}

func ToBytes(bigInt *big.Int, padding int) []byte {
	return bytes.PadLeft(bigInt.Bytes(), padding)
}

func ToBytesLE(bigInt *big.Int, padding int) []byte {
	return bytes.Reverse(ToBytes(bigInt, padding))
}
