package day01dustyshed

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

type occurenceId struct {
	Occurence int
	Id        string
}

const Day string = "01"

func LeastCommonIds(ids []string) []string {
	occurenceIds := idsByFrequency(ids)

	return []string{
		occurenceIds[0].Id,
		occurenceIds[1].Id,
		occurenceIds[2].Id,
	}
}

func MostCommonIds(ids []string) []string {
	occurenceIds := idsByFrequency(ids)

	return []string{
		occurenceIds[len(occurenceIds)-1].Id,
		occurenceIds[len(occurenceIds)-2].Id,
		occurenceIds[len(occurenceIds)-3].Id,
	}
}

func idsByFrequency(ids []string) []occurenceId {
	var occurences map[string]int = make(map[string]int, len(ids))

	for _, id := range ids {
		if count, ok := occurences[id]; ok {
			occurences[id] = count + 1
		} else {
			occurences[id] = 1
		}
	}

	var occurenceIds []occurenceId = make([]occurenceId, 0, len(occurences))

	for id, count := range occurences {
		occurenceIds = append(occurenceIds, occurenceId{
			Occurence: count,
			Id:        id,
		})
	}

	slices.SortFunc(occurenceIds, func(i, j occurenceId) int { return i.Occurence - j.Occurence })

	return occurenceIds
}

func Product(ids []string) int {
	return convAtoI(ids[0]) *
		convAtoI(ids[1]) *
		convAtoI(ids[2])
}

func convAtoI(s string) int {
	nr, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}

	return nr
}

func solve(filePath string) {
	lines := utils.ReadFileAsLines(filePath)

	mostCommontIds := MostCommonIds(lines)
	leastCommontIds := LeastCommonIds(lines)
	fmt.Printf("Multiple(mostCommontIds): %v\n", Product(mostCommontIds))
	fmt.Printf("Multiple(leastCommontIds): %v\n", Product(leastCommontIds))
}

func init() {
	runner.Register(Day, solve)
}
