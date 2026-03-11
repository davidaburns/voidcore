package crypto

import "math/big"

/*
SRP6: https://datatracker.ietf.org/doc/html/rfc2945
A : Client Public Key
a : Client Private Key
B : Server Public Key
b : Server Private Key
N : Large Safe Prime
g : Generator
k : K Value
s : Salt
U : Username
p : Password
v : Password Verifier
M1 : Client Proof (First sent by client, calculated by both)
M2 : Server Proof (First sent by server, calculated by both)
M : (Client or Server) Proof
S : S Key
K : Session Key
*/

type LargeSafePrimeValue [32]byte
type Salt [32]byte
type PasswordVerifier [32]byte
type Key [32]byte
type SessionKey [40]byte

var LargeSafePrime = LargeSafePrimeValue {
	0x89, 0x4b, 0x64, 0x5e, 0x89, 0xe1, 0x53, 0x5b,
    0xbd, 0xad, 0x5b, 0x8b, 0x29, 0x06, 0x50, 0x53,
    0x08, 0x01, 0xb1, 0x8e, 0xbf, 0xbf, 0x5e, 0x8f,
    0xab, 0x3c, 0x82, 0x87, 0x2a, 0x3e, 0x9b, 0xb7,
}

var Generator = big.NewInt(7)
var K = big.NewInt(3)

func CalculatePasswordVerifier() PasswordVerifier {
	panic("")
}

func CalculateX() [20]byte {
	panic("")
}

func CalculateU() [20]byte {
	panic("")
}

func CalculateServerPublicKey() [32]byte {
	panic("")
}

func CalculateClientPublicKey() [32]byte {
	panic("")
}

func CalculateClientSKey() [32]byte {
	panic("")
}

func CalculateServerSKey() [32]byte {
	panic("")
}

func CalculateServerSessionKey() [40]byte {
	panic("")
}

func CalculateClientSessionKey() [40]byte {
	panic("")
}

func CalculateServerProof() [20]byte {
	panic("")
}

func CalculateClientProof() [20]byte {
	panic("")
}

func CalculateReconnectProof() [20]byte {
	panic("")
}

func CalculateInterleave() [40]byte {
	panic("")
}

func CalculateXorHash() [20]byte {
	panic("")
}

func splitSKey() []byte {
	panic("")
}
