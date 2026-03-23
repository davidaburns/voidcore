package crypto

import (
	"bytes"
	"strings"
	"testing"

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
			if  !bytes.Equal(got, expected) {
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
}
