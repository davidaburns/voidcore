package crypto

import (
	"bytes"
	"testing"

	b "github.com/davidaaronburns/voidcore/internal/bytes"
	"github.com/davidaaronburns/voidcore/internal/test"
)

func TestCalculateX(t *testing.T) {
	t.Run("calculate_x_salt_values.txt", func(t *testing.T) {
		data := test.LoadSrp6TestFile("test_data/calculate_x_salt_values.txt")
		for i, row := range data {
			salt := b.Reverse(test.DecodeHexString(row[0]))
			expected := test.DecodeHexString(row[1])

			got := CalculateX("USERNAME123", "PASSWORD123", salt)
			if  !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})

	t.Run("calculate_x_values.txt", func(t *testing.T) {
		salt := b.Reverse(test.DecodeHexString("CAC94AF32D817BA64B13F18FDEDEF92AD4ED7EF7AB0E19E9F2AE13C828AEAF57"))

		data := test.LoadSrp6TestFile("test_data/calculate_x_values.txt")
		for i, row := range data {
			username := row[0]
			password := row[1]
			expected := test.DecodeHexString(row[2])

			got := CalculateX(username, password, salt)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})
}

func TestCalculatePasswordVerifier(t *testing.T) {
	t.Run("calculate_v_values.txt", func(t *testing.T) {
		data := test.LoadSrp6TestFile("test_data/calculate_v_values.txt")
		for i, row := range data {
			username := row[0]
			password := row[1]
			salt := b.Reverse(test.DecodeHexString(row[2]))
			expected := b.Reverse(test.DecodeHexString(row[3]))

			got := CalculatePasswordVerifier(username, password, salt)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})
}

func TestCalculateServerPublicKey(t *testing.T) {
	t.Run("calculate_b_values.txt", func(t *testing.T) {
		data := test.LoadSrp6TestFile("test_data/calculate_b_values.txt")
		for i, row := range data[:1] {
			verifier := test.DecodeHexString(row[0])
			privateKey := test.DecodeHexString(row[1])
			expected := b.Reverse(test.DecodeHexString(row[2]))

			got := CalculateServerPublicKey(verifier, privateKey)
			if !bytes.Equal(got, expected) {
				t.Errorf("row %d: got %x, expected %x", i, got, expected)
			}
		}
	})
}
