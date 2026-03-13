package crypto

import (
	"bytes"
	"testing"

	b "github.com/davidaaronburns/voidcore/internal/bytes"
	"github.com/davidaaronburns/voidcore/internal/test"
)

func TestCalculateX(t *testing.T) {
	t.Run("calculate_x.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_x.csv")
		for i, row := range data {
			username := row[0]
			password := row[1]
			salt := test.DecodeHexString(row[2])
			expected := b.Reverse(test.DecodeHexString(row[3]))

			got := CalculateX(username, password, salt)
			if  !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})
}

func TestCalculatePasswordVerifier(t *testing.T) {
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
}

func TestCalculateServerPublicKey(t *testing.T) {
	t.Run("calculate_server_public_key.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_server_public_key.csv")
		for i, row := range data[:1] {
			verifier := b.Reverse(test.DecodeHexString(row[0]))
			privateKey := b.Reverse(test.DecodeHexString(row[1]))
			expected := test.DecodeHexString(row[2])

			got := CalculateServerPublicKey(verifier, privateKey)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})
}

func TestCalculateU(t *testing.T) {
	t.Run("calculate_u_values.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_u.csv")
		for i, row := range data {
			clientPublicKey := test.DecodeHexString(row[0])
			serverPublicKey := test.DecodeHexString(row[1])
			expected := b.Reverse(test.DecodeHexString(row[2]))

			got := CalculateU(clientPublicKey, serverPublicKey)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})
}

func TestCalculateInterleave(t *testing.T) {
	t.Run("calculate_interleaved.csv", func(t *testing.T) {
		data := test.LoadCsvFile("test_data/calculate_interleaved.csv")
		for i, row := range data[:1] {
			sKey := test.DecodeHexString(row[0])
			expected := test.DecodeHexString(row[1])

			got := CalculateInterleave(sKey)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})
}
