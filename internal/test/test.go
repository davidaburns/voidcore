package test

import (
	"bufio"
	"encoding/csv"
	"encoding/hex"
	"os"
	"strings"
)

func LoadSrp6TestFile(path string) [][]string {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var data [][]string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		data = append(data, strings.Fields(line))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return data
}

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
