package runner

import "sort"

type Solver map[string]func(string)

var solvers Solver

func Register(day string, solver func(string)) {
	if solvers == nil {
		solvers = make(Solver)
	}

	solvers[day] = solver
}

func AvailableDays() (puzzles []string) {
	puzzles = make([]string, 0)
	for puzzle := range solvers {
		puzzles = append(puzzles, puzzle)
	}

	sort.Strings(puzzles)

	return
}

func Solvers() Solver {
	return solvers
}
