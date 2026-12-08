package day08wordpass_test

import (
	"testing"

	. "github.com/ewoutquax/advent-of-code-2026/day08-word-pass"
	"github.com/stretchr/testify/assert"
)

func TestParseInput(t *testing.T) {
	metaData := ParseInput(testInput())

	assert := assert.New(t)
	assert.IsType(MetaData{}, metaData)
	assert.Equal("abcde", metaData.Seed)
	assert.Equal(60, metaData.Start)
	assert.Equal(8, metaData.Length)
}

func TestFindPassword(t *testing.T) {
	metaData := ParseInput(testInput())
	password := FindPassword(metaData)

	assert.Equal(t, "dceacbed", password)
}
func testInput() []string {
	return []string{
		"Seed: nbwqgjfk",
		"Password start: 290",
		"Password length: 16",
	}
}
