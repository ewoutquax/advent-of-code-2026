package utils

import (
	"os"
	"strings"
)

func ReadFileAsLine(filePath string) string {
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}
	return strings.Trim(string(bytes), "\n)")
}

func ReadFileAsLines(filePath string) []string {
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}
	raw := strings.Trim(string(bytes), "\n")

	return strings.Split(raw, "\n")
}

func ReadFileAsBlocks(filePath string) [][]string {
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}

	raw := strings.Trim(string(bytes), "\n")

	parts := strings.Split(raw, "\n\n")

	var blocks [][]string = make([][]string, len(parts))

	for idx, part := range parts {
		blocks[idx] = strings.Split(part, "\n")
	}

	return blocks
}
