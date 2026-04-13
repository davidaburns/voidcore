package srp6

import (
	"bytes"
	"strings"
	"testing"

	byteutils "github.com/davidaaronburns/voidcore/internal/bytes"
	"github.com/davidaaronburns/voidcore/internal/test"
)

func TestSRP6(t *testing.T) {
	t.Run("calculate_x.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_x.csv")
		for i, row := range data {
			username := row[0]
			password := row[1]
			salt := test.DecodeHexString(row[2])
			expected := test.DecodeHexString(row[3])

			got := CalculateX(username, password, salt)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})

	t.Run("calculate_verifier.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_verifier.csv")
		for i, row := range data {
			username := row[0]
			password := row[1]
			salt := test.DecodeHexString(row[2])
			expected := test.DecodeHexString(row[3])

			got := CalculatePasswordVerifier(username, password, salt)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})

	t.Run("calculate_server_public_key.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_server_public_key.csv")
		for i, row := range data {
			verifier := test.DecodeHexString(row[0])
			privateKey := test.DecodeHexString(row[1])
			expected := test.DecodeHexString(row[2])

			got := CalculateServerPublicKey(verifier, privateKey)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})

	t.Run("calculate_u_values.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_u.csv")
		for i, row := range data {
			clientPublicKey := test.DecodeHexString(row[0])
			serverPublicKey := test.DecodeHexString(row[1])
			expected := test.DecodeHexString(row[2])

			got := CalculateU(clientPublicKey, serverPublicKey)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})

	t.Run("calculate_interleaved.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_interleaved.csv")
		for i, row := range data {
			sKey := test.DecodeHexString(row[0])
			expected := test.DecodeHexString(row[1])

			got := CalculateInterleave(sKey)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})

	t.Run("calculate_server_s.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_server_s.csv")
		for i, row := range data {
			clientPublicKey := test.DecodeHexString(row[0])
			verifier := test.DecodeHexString(row[1])
			u := test.DecodeHexString(row[2])
			serverPrivateKey := test.DecodeHexString(row[3])
			expected := test.DecodeHexString(row[4])

			got := CalculateServerSKey(clientPublicKey, verifier, u, serverPrivateKey)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})

	t.Run("calculate_server_session_key.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_server_session_key.csv")
		for i, row := range data {
			clientPublicKey := test.DecodeHexString(row[0])
			serverPrivateKey := test.DecodeHexString(row[1])
			passwordVerifier := test.DecodeHexString(row[2])
			expected := test.DecodeHexString(row[3])
			serverPublicKey := CalculateServerPublicKey(passwordVerifier, serverPrivateKey)

			got := CalculateSessionKey(clientPublicKey, serverPublicKey, passwordVerifier, serverPrivateKey)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})

	t.Run("calculate_client_proof.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_client_proof.csv")
		for i, row := range data[:1] {
			username := row[0]
			salt := test.DecodeHexString(row[1])
			clientPublicKey := test.DecodeHexString(row[2])
			serverPublicKey := test.DecodeHexString(row[3])
			sessionKey := test.DecodeHexString(row[4])
			expected := test.DecodeHexString(row[5])

			got := CalculateClientProof(username, salt, clientPublicKey, serverPublicKey, sessionKey)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})

	t.Run("calculate_client_proof.csv - username is case sensitive", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_client_proof.csv")
		for i, row := range data[:1] {
			username := row[0]
			salt := test.DecodeHexString(row[1])
			clientPublicKey := test.DecodeHexString(row[2])
			serverPublicKey := test.DecodeHexString(row[3])
			sessionKey := test.DecodeHexString(row[4])

			first := CalculateClientProof(strings.ToLower(username), salt, clientPublicKey, serverPublicKey, sessionKey)
			second := CalculateClientProof(strings.ToUpper(username), salt, clientPublicKey, serverPublicKey, sessionKey)
			if !bytes.Equal(first, second) {
				t.Errorf("row %d: got %x, expected %x", i, first, second)
			}
		}
	})

	t.Run("calculate_server_proof.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_server_proof.csv")
		for i, row := range data {
			clientPublicKey := test.DecodeHexString(row[0])
			clientProof := test.DecodeHexString(row[1])
			sessionKey := test.DecodeHexString(row[2])
			expected := test.DecodeHexString(row[3])

			got := CalculateServerProof(clientPublicKey, clientProof, sessionKey)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})

	t.Run("calculate_reconnect_proof.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_reconnect_proof.csv")
		for i, row := range data {
			username := row[0]
			clientData := test.DecodeHexString(row[1])
			serverData := test.DecodeHexString(row[2])
			sessionKey := test.DecodeHexString(row[3])
			expected := test.DecodeHexString(row[4])

			got := CalculateReconnectProof(username, clientData, serverData, sessionKey)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})

	t.Run("oiramario/wow_srp6/test5", func(t *testing.T) {
		verifier := byteutils.Reverse(test.DecodeHexString("870A98A3DA8CCAFE6B2F4B0C43A022A0C6CEF4374BA4A50CEBF3FACA60237DC4"))
		serverPrivateKey := byteutils.Reverse(test.DecodeHexString("ACDCB7CB1DE67DB1D5E0A37DAE80068BCCE062AE0EDA0CBEADF560BCDAE6D6B9"))
		expected := byteutils.Reverse(test.DecodeHexString("85A204C987B68764FA69C523E32B940D1E1822B9E0F134FDC5086B1408A2BB43"))

		got := CalculateServerPublicKey(verifier, serverPrivateKey)
		if !bytes.Equal(got, expected) {
			t.Errorf("got %x, expected %x", got, expected)
		}
	})

	t.Run("oiramario/wow_srp6/test12", func(t *testing.T) {
		username := "7WG6SHZL33JMGPO4"
		sessionKey := test.DecodeHexString("77a4d39cf9c0bf373ef870bd2941c339c575fdd1cbaa31c919ea7bd5023267d303e20fec9a9c402f")
		clientPublicKey := byteutils.Reverse(test.DecodeHexString("0095FE039AFE5E1BADE9AC0CAEC3CB73D2D08BBF4CA8ADDBCDF0CE709ED5103F"))
		serverPublicKey := byteutils.Reverse(test.DecodeHexString("00B0C41F58CCE894CFB816FA72CA344C9FE2ED7CE799452ADBA7ABDCD26EAE75"))
		salt := byteutils.Reverse(test.DecodeHexString("00a4a09e0b5aca438b8cd837d0816ca26043dbd1eaef138eef72dcf3f696d03d"))
		expected := byteutils.Reverse(test.DecodeHexString("7D07022B4064CCE633D679F61C6B212B6F8BC5C3"))

		got := CalculateClientProof(
			username,
			salt,
			clientPublicKey,
			serverPublicKey,
			sessionKey,
		)

		if !bytes.Equal(got, expected) {
			t.Errorf("got %x, expected %x", got, expected)
		}
	})

	t.Run("oiramario/wow_srp6/e2e-simulation", func(t *testing.T) {
		username := "Mario"
		password := "5#BB-:*!skTu"
		salt, _ := byteutils.GenerateRandom(SaltSize)
		serverPrivateKey, _ := byteutils.GenerateRandom(PrivateKeySize)
		clientPrivateKey, _ := byteutils.GenerateRandom(PrivateKeySize)

		verifier := CalculatePasswordVerifier(username, password, salt)
		serverPublicKey := CalculateServerPublicKey(verifier, serverPrivateKey)
		clientPublicKey := CalculateClientPublicKey(clientPrivateKey)
		clientX := CalculateX(username, password, salt)
		clientU := CalculateU(clientPublicKey, serverPublicKey)
		clientSKey := CalculateClientSKey(serverPublicKey, clientU, clientX, clientPrivateKey)
		clientK := CalculateInterleave(clientSKey)
		clientProofClient := CalculateClientProof(username, salt, clientPublicKey, serverPublicKey, clientK)
		serverU := CalculateU(clientPublicKey, serverPublicKey)
		serverSKey := CalculateServerSKey(clientPublicKey, verifier, serverU, serverPrivateKey)
		serverK := CalculateInterleave(serverSKey)
		clientProofServer := CalculateClientProof(username, salt, clientPublicKey, serverPublicKey, serverK)

		if !bytes.Equal(clientProofClient, clientProofServer) {
			t.Errorf("got %x, expected %x", clientProofServer, clientProofClient)
		}
	})

	t.Run("test_account/e2e-simulation", func(t *testing.T) {
		username := "test2"
		password := "test123"
		verifier := test.DecodeHexString("a268d5677cee2b30baffeaf7b96461016acbf27db84c1989cf0f4d065788941b")
		salt := test.DecodeHexString("c09da68d6ed545180c6780c7093cb4449b9ca4c3372602f2ebc0e4d1cb56c8e7")
		serverPrivateKey, _ := byteutils.GenerateRandom(PrivateKeySize)
		clientPrivateKey, _ := byteutils.GenerateRandom(PrivateKeySize)

		serverPublicKey := CalculateServerPublicKey(verifier, serverPrivateKey)
		clientPublicKey := CalculateClientPublicKey(clientPrivateKey)
		clientX := CalculateX(username, password, salt)
		clientU := CalculateU(clientPublicKey, serverPublicKey)
		clientSKey := CalculateClientSKey(serverPublicKey, clientU, clientX, clientPrivateKey)
		clientK := CalculateInterleave(clientSKey)
		clientProofClient := CalculateClientProof(username, salt, clientPublicKey, serverPublicKey, clientK)
		serverU := CalculateU(clientPublicKey, serverPublicKey)
		serverSKey := CalculateServerSKey(clientPublicKey, verifier, serverU, serverPrivateKey)
		serverK := CalculateInterleave(serverSKey)
		clientProofServer := CalculateClientProof(username, salt, clientPublicKey, serverPublicKey, serverK)

		if !bytes.Equal(clientProofClient, clientProofServer) {
			t.Errorf("got %x, expected %x", clientProofServer, clientProofClient)
		}
	})

	t.Run("test_account", func(t *testing.T) {
		username := "test"
		password := "test123"
		salt := test.DecodeHexString("ee65826a9a7fa1600e43b5dc63a89a9a0e5f61dcdd43f49fdf6cf6dfb3a517a2")
		expected := test.DecodeHexString("5c915bdc1ccefd3c7f9c2dbed83b38311fff322da40c6cb8ce096172c5930381")

		got := CalculatePasswordVerifier(username, password, salt)
		if !bytes.Equal(got, expected) {
			t.Errorf("got %x, expected %x", got, expected)
		}
	})

	t.Run("live_failure_repro", func(t *testing.T) {
		username := "TEST"
		salt := test.DecodeHexString("ee65826a9a7fa1600e43b5dc63a89a9a0e5f61dcdd43f49fdf6cf6dfb3a517a2")
		verifier := test.DecodeHexString("5c915bdc1ccefd3c7f9c2dbed83b38311fff322da40c6cb8ce096172c5930381")
		b := test.DecodeHexString("6a61d47bc0ef371b4dd4cb6f1241cc051ca0120e3c1422799cfa2976dac49594")
		B := test.DecodeHexString("cec84623aaf17048945c1d78d3cb9f67bbd7f59d20a3de8e3e7431d6e311e61a")
		A := test.DecodeHexString("545c08ab29c2a1ac02a8748172a021e36790d49b0f9c2b6a7c00b9225ca5b75d")
		expectedM1 := test.DecodeHexString("ba896cef30f54e4d387cc484d9a3b03592f29702")

		K := CalculateSessionKey(A, B, verifier, b)
		M1a := CalculateClientProof(username, salt, A, B, K)
		M1b := CalculateClientProof(username, byteutils.Reverse(salt), A, B, K)
		M1c := CalculateClientProof(username, salt, byteutils.Reverse(A), B, K)
		M1d := CalculateClientProof(username, salt, A, byteutils.Reverse(B), K)
		K_revA := CalculateSessionKey(byteutils.Reverse(A), B, verifier, b)
		K_revB := CalculateSessionKey(A, byteutils.Reverse(B), verifier, b)
		K_revV := CalculateSessionKey(A, B, byteutils.Reverse(verifier), b)

		M1_revKA := CalculateClientProof(username, salt, A, B, K_revA)
		M1_revKB := CalculateClientProof(username, salt, A, B, K_revB)
		M1_revKV := CalculateClientProof(username, salt, A, B, K_revV)

		t.Logf("K  = %x", K)
		t.Logf("M1 baseline  = %x", M1a)
		t.Logf("M1 rev salt  = %x", M1b)
		t.Logf("M1 rev A     = %x", M1c)
		t.Logf("M1 rev B     = %x", M1d)
		t.Logf("M1 client M1 = %x", expectedM1)
		t.Logf("M1 K rev A = %x", M1_revKA)
		t.Logf("M1 K rev B = %x", M1_revKB)
		t.Logf("M1 K rev V = %x", M1_revKV)

		if !bytes.Equal(M1a, expectedM1) {
			t.Fail()
		}
	})
}
