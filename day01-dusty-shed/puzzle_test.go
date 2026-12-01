package day01dustyshed_test

import (
	"fmt"

	"testing"

	. "github.com/ewoutquax/advent-of-code-2026/day01-dusty-shed"
	"github.com/stretchr/testify/assert"
)

func TestMostCommonIds(t *testing.T) {
	commonIds := MostCommonIds(testInput())

	assert := assert.New(t)
	assert.Len(commonIds, 3)

	assert.Contains(commonIds, "76")
	assert.Contains(commonIds, "57")
	assert.Contains(commonIds, "43")
}

func TestLeastCommonIds(t *testing.T) {
	commonIds := LeastCommonIds(testInput())

	assert := assert.New(t)
	assert.Len(commonIds, 3)

	fmt.Printf("commonIds: %v\n", commonIds)

	assert.Contains(commonIds, "45")
	assert.Contains(commonIds, "78")
	assert.Contains(commonIds, "55")
}

func TestProduct(t *testing.T) {
	commonIds := MostCommonIds(testInput())

	multiple := Product(commonIds)
	assert.Equal(t, 186276, multiple)
}

func testInput() []string {
	return []string{
		"57",
		"57",
		"55",
		"57",
		"76",
		"78",
		"57",
		"45",
		"43",
		"78",
		"43",
		"76",
		"43",
		"78",
		"57",
		"45",
		"57",
		"76",
		"43",
		"43",
		"76",
	}
}
