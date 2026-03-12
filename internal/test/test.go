package test

import (
	"encoding/csv"
	"encoding/hex"
	"os"
	"strings"
)

func LoadCsvFile(path string) [][]string {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		panic(err)
	}

	return records
}

func DecodeHexString(s string) []byte {
	val, err := hex.DecodeString(strings.TrimPrefix(s, "0x"))
	if err != nil {
		panic(err)
	}

	return val
}
