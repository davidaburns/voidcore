package crypto

import (
	"crypto/sha1"
	"math/big"
	"slices"
	"strings"

	"github.com/davidaaronburns/voidcore/internal/bigint"
	"github.com/davidaaronburns/voidcore/internal/bytes"
)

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

type ReconnectSeedData [16]byte
type ProofValue [20]byte
type LargeSafePrimeValue [32]byte
type Salt [32]byte
type PasswordVerifier [32]byte
type Key [32]byte
type SessionKey [40]byte

var (
	LargeSafePrime = []byte {
		0xb7, 0x9b, 0x3e, 0x2a, 0x87, 0x82, 0x3c, 0xab,
		0x8f, 0x5e, 0xbf, 0xbf, 0x8e, 0xb1, 0x1, 0x8,
		0x53, 0x50, 0x6, 0x29, 0x8b, 0x5b, 0xad, 0xbd,
		0x5b, 0x53, 0xe1, 0x89, 0x5e, 0x64, 0x4b, 0x89,
	}

	XorHash = []byte {
		0xDD, 0x7B, 0xB0, 0x3A, 0x38, 0xAC, 0x73, 0x11,
		0x03, 0x98, 0x7C, 0x5A, 0x50, 0x6F, 0xCA, 0x96,
		0x6C, 0x7B, 0xC2, 0xA7,
	}

	N = bigint.FromBytes(bytes.Reverse(LargeSafePrime))
	G = big.NewInt(7)
	K = big.NewInt(3)
)


func CalculatePasswordVerifier(
	username string,
	password string,
	salt []byte,
) []byte {
	x := bigint.FromBytesLE(CalculateX(username, password, salt))
	v := bigint.New().Exp(G, x, N)

	return bigint.ToBytesLE(v, 32)
}

func CalculateServerPublicKey(
	verifier []byte,
	serverPrivateKey []byte,
) []byte {
	v := bigint.FromBytesLE(verifier)
	b := bigint.FromBytesLE(serverPrivateKey)

	kv := bigint.New().Mul(K, v)
	pub := bigint.New().Exp(G, b, N)

	return bigint.ToBytesLE(pub.Add(pub, kv).Mod(pub, N), 32)
}

func CalculateServerSKey(
	clientPublicKey []byte,
	passwordVerifier []byte,
	u []byte,
	serverPrivateKey []byte,
) []byte {
	S := bigint.New().Exp(
		bigint.FromBytesLE(passwordVerifier),
		bigint.FromBytesLE(u),
		N,
	)

	S.Mul(S, bigint.FromBytesLE(clientPublicKey))
	S.Exp(S, bigint.FromBytesLE(serverPrivateKey), N)

	return bigint.ToBytesLE(S, 32)
}

func CalculateSessionKey(
	clientPublicKey []byte,
	serverPublicKey []byte,
	passwordVerifier []byte,
	serverPrivateKey []byte,
) []byte {
	u := CalculateU(clientPublicKey, serverPublicKey)
	S := CalculateServerSKey(clientPublicKey, passwordVerifier, u, serverPrivateKey)

	return CalculateInterleave(S)
}

func CalculateServerProof(
	clientPublicKey []byte,
	clientProof []byte,
	sessionKey []byte,
) []byte {
	h := sha1.New()
	h.Write(clientPublicKey)
	h.Write(clientProof)
	h.Write(sessionKey)

	return h.Sum(nil)
}

func CalculateClientProof(
	username string,
	salt []byte,
	clientPublicKey []byte,
	serverPublicKey []byte,
	sessionKey []byte,
) []byte {
	hashedUsername := sha1.Sum([]byte(strings.ToUpper(username)))

	h := sha1.New()
	h.Write(XorHash)
	h.Write(hashedUsername[:])
	h.Write(salt)
	h.Write(clientPublicKey)
	h.Write(serverPublicKey)
	h.Write(sessionKey)

	return h.Sum(nil)
}

func CalculateReconnectProof(
	username string,
	clientData []byte,
	serverData []byte,
	sessionKey []byte,
) []byte {
	h := sha1.New()
	h.Write([]byte(strings.ToUpper(username)))
	h.Write(clientData)
	h.Write(serverData)
	h.Write(sessionKey)

	return h.Sum(nil)
}

func CalculateX(
	username string,
	password string,
	salt []byte,
) []byte {
	interim := sha1.Sum([]byte(strings.ToUpper(username) + ":" + strings.ToUpper(password)))
	x := sha1.Sum(slices.Concat(salt, interim[:]))

	return x[:]
}

func CalculateU(
	clientPublicKey []byte,
	serverPublicKey []byte,
) []byte {
	u := sha1.Sum(slices.Concat(clientPublicKey, serverPublicKey))
	return u[:]
}

func CalculateInterleave(sKey []byte) []byte {
	split := splitSKey(sKey)
	var e []byte
	var f []byte
	for i, elem := range split {
		if i % 2 == 0 {
			e = append(e, elem)
		} else {
			f = append(f, elem)
		}
	}

	g := sha1.Sum(e)
	h := sha1.Sum(f)

	sessionKey := make([]byte, 40)
	for i := range 20 {
		sessionKey[i*2] = g[i]
		sessionKey[(i*2)+1] = h[i]
	}

	return sessionKey
}

func splitSKey(key []byte) []byte {
	for len(key) > 0 && key[0] == 0 {
		key = key[2:]
	}

	return key
}
