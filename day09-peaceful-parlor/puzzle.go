package day09peacefulparlor

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

type (
	Direction uint
	Group     int

	Tile struct {
		Group
		Location           image.Point
		Char               string
		PossibleChars      []string
		RequiredPortsValue int
		OptionalPortsValue int
	}
	Mainboard struct {
		nested     int
		Tiles      map[image.Point]*Tile
		MaxX       int
		MaxY       int
		NrGroups   int
		MaxGroupNr Group
	}
)

const (
	DirectionUp    Direction = 1
	DirectionRight Direction = 2
	DirectionDown  Direction = 4
	DirectionLeft  Direction = 8
)
const Day string = "09"

var CharToBinary = map[string]int{
	"#": 0,
	".": 0,
	"L": 3,
	"|": 5,
	"F": 6,
	"J": 9,
	"-": 10,
	"7": 12,
}

func (t *Tile) IsUnknown() bool { return t.Char == "." }
func (t *Tile) IsKnown() bool   { return !t.IsUnknown() }

func (t *Tile) FindPossibleChars() error {
	t.PossibleChars = make([]string, 0)
	if t.Char != "." {
		return nil
	}

	for char := range CharToBinary {
		if char != "." && char != "#" {
			t.PossibleChars = append(t.PossibleChars, char)
		}
	}

	// Check for too many required ports
	if t.RequiredPortsValue == 15 ||
		t.RequiredPortsValue == int(15-DirectionUp) ||
		t.RequiredPortsValue == int(15-DirectionRight) ||
		t.RequiredPortsValue == int(15-DirectionDown) ||
		t.RequiredPortsValue == int(15-DirectionLeft) {
		return fmt.Errorf("Too many required ports used")
	}

	if t.RequiredPortsValue&int(DirectionUp) == int(DirectionUp) {
		t.PossibleChars = intersect(t.PossibleChars, []string{"L", "|", "J"})
	}
	if t.RequiredPortsValue&int(DirectionRight) == int(DirectionRight) {
		t.PossibleChars = intersect(t.PossibleChars, []string{"L", "F", "-"})
	}
	if t.RequiredPortsValue&int(DirectionDown) == int(DirectionDown) {
		t.PossibleChars = intersect(t.PossibleChars, []string{"|", "F", "7"})
	}
	if t.RequiredPortsValue&int(DirectionLeft) == int(DirectionLeft) {
		t.PossibleChars = intersect(t.PossibleChars, []string{"J", "-", "7"})
	}

	if t.OptionalPortsValue|int(DirectionUp) != t.OptionalPortsValue {
		t.PossibleChars = intersect(t.PossibleChars, []string{"F", "-", "7"})
	}
	if t.OptionalPortsValue|int(DirectionRight) != t.OptionalPortsValue {
		t.PossibleChars = intersect(t.PossibleChars, []string{"J", "|", "7"})
	}
	if t.OptionalPortsValue|int(DirectionDown) != t.OptionalPortsValue {
		t.PossibleChars = intersect(t.PossibleChars, []string{"L", "-", "J"})
	}
	if t.OptionalPortsValue|int(DirectionLeft) != t.OptionalPortsValue {
		t.PossibleChars = intersect(t.PossibleChars, []string{"L", "F", "|"})
	}

	slices.Sort(t.PossibleChars)
	return nil
}

func (t *Tile) DeepCopy() *Tile {
	deepCopy := Tile{
		Group:              t.Group,
		Location:           t.Location,
		Char:               t.Char,
		RequiredPortsValue: t.RequiredPortsValue,
		OptionalPortsValue: t.OptionalPortsValue,
	}

	copy(deepCopy.PossibleChars, t.PossibleChars)

	return &deepCopy
}

func (m Mainboard) DeepCopy() Mainboard {
	deepCopy := Mainboard{
		nested:     m.nested + 1,
		Tiles:      make(map[image.Point]*Tile, len(m.Tiles)),
		MaxX:       m.MaxX,
		MaxY:       m.MaxY,
		NrGroups:   m.NrGroups,
		MaxGroupNr: m.MaxGroupNr,
	}

	for loc, tile := range m.Tiles {
		deepCopy.Tiles[loc] = tile.DeepCopy()
	}

	return deepCopy
}

func (m Mainboard) PrintTimeMs() int {
	var sum int = 0
	for y := range m.MaxY + 1 {
		for x := range m.MaxX + 1 {
			t := printTimeChar(m.Tiles[image.Pt(x, y)].Char) * (1 + y + x*1000)
			// fmt.Printf("%d,%d: %v\n", x, y, t)
			sum += t
		}
	}

	return sum
}

func printTimeChar(char string) int {
	return map[string]int{
		"|": 2,
		"-": 3,
		"F": 5,
		"7": 7,
		"L": 11,
		"J": 13,
		".": 0,
		"#": 0,
	}[char]
}

func (m *Mainboard) SetTileChar(loc image.Point, char string) error {
	t := m.Tiles[loc]
	t.Char = char

	if char != "." && char != "#" {
		m.NrGroups++
		m.MaxGroupNr++

		t.Group = Group(m.MaxGroupNr)
	}

	// Close port, or set required ports, in the surrounding tiles
	if tileUp, ok := m.Tiles[t.Location.Add(image.Pt(0, -1))]; ok {
		switch t.Char {
		case "#", "F", "-", "7":
			tileUp.OptionalPortsValue ^= int(DirectionDown)
		case "L", "|", "J":
			tileUp.RequiredPortsValue |= int(DirectionDown)
		}
	}
	if tileRight, ok := m.Tiles[t.Location.Add(image.Pt(1, 0))]; ok {
		switch t.Char {
		case "#", "|", "J", "7":
			tileRight.OptionalPortsValue ^= int(DirectionLeft)
		case "L", "F", "-":
			tileRight.RequiredPortsValue |= int(DirectionLeft)
		}
	}

	if tileDown, ok := m.Tiles[t.Location.Add(image.Pt(0, 1))]; ok {
		switch t.Char {
		case "#", "L", "J", "-":
			tileDown.OptionalPortsValue ^= int(DirectionUp)
		case "|", "F", "7":
			tileDown.RequiredPortsValue |= int(DirectionUp)
		}
	}
	if tileLeft, ok := m.Tiles[t.Location.Add(image.Pt(-1, 0))]; ok {
		switch t.Char {
		case "#", "L", "|", "F":
			tileLeft.OptionalPortsValue ^= int(DirectionRight)
		case "J", "-", "7":
			tileLeft.RequiredPortsValue |= int(DirectionRight)
		}
	}

	// Check for existing tiles, making a connTileCurrent with this one, and then merge them into the same group
	connTileCurrent := CharToBinary[t.Char]
	if connTileCurrent&int(DirectionUp) == int(DirectionUp) {
		if tileUp := m.Tiles[t.Location.Add(image.Pt(0, -1))]; tileUp.Char != "." {
			if err := m.mergeGroups(t, tileUp); err != nil {
				return err
			}
		}
	}
	if connTileCurrent&int(DirectionRight) == int(DirectionRight) {
		if tileRight := m.Tiles[t.Location.Add(image.Pt(1, 0))]; tileRight.Char != "." {
			if err := m.mergeGroups(t, tileRight); err != nil {
				return err
			}
		}
	}
	if connTileCurrent&int(DirectionDown) == int(DirectionDown) {
		if tileDown := m.Tiles[t.Location.Add(image.Pt(0, 1))]; tileDown.Char != "." {
			if err := m.mergeGroups(t, tileDown); err != nil {
				return err
			}
		}
	}
	if connTileCurrent&int(DirectionLeft) == int(DirectionLeft) {
		if tileLeft := m.Tiles[t.Location.Add(image.Pt(-1, 0))]; tileLeft.Char != "." {
			if err := m.mergeGroups(t, tileLeft); err != nil {
				return err
			}
		}
	}

	return nil
}

func (t *Tile) DeductValue(m *Mainboard) (bool, error) {
	err := t.FindPossibleChars()
	if err != nil {
		return false, err
	}

	var isUpdated bool = false
	if len(t.PossibleChars) == 1 {
		if err := m.SetTileChar(t.Location, t.PossibleChars[0]); err != nil {
			return false, err
		}
		isUpdated = true
	}

	return isUpdated, nil
}

func (m *Mainboard) mergeGroups(tile1, tile2 *Tile) error {
	m.NrGroups--
	// fmt.Printf(
	// 	"merging group %v and %v of tile %s (%s) and %s (%s); remaining NrGroups: %d\n",
	// 	tile1.Group,
	// 	tile2.Group,
	// 	tile1.Location.String(),
	// 	tile1.Char,
	// 	tile2.Location.String(),
	// 	tile2.Char,
	// 	m.NrGroups,
	// )

	if tile1.Group == tile2.Group && m.NrGroups >= 1 {
		// We're creating an inner loop of tiles, without using all existing tiles
		return fmt.Errorf("Creating an inner loop")
	}

	minGroupNr := min(tile1.Group, tile2.Group)
	maxGroupNr := max(tile1.Group, tile2.Group)

	for _, tile := range m.Tiles {
		if tile.Group == maxGroupNr {
			tile.Group = minGroupNr
		}
	}

	return nil
}

func FillComplete(m Mainboard) (Mainboard, error) {
	if err := DeduceValuesAllTiles(&m); err != nil {
		// fmt.Printf("DeduceValuesAllTiles for mainboard-%d gives error: %v\n", m.nested, err.Error())
		return Mainboard{}, err
	}

	if m.NrGroups > 1 {
		// fmt.Printf("Mainboard-%d contains nrgroups: %d\n", m.nested, m.NrGroups)

		var tileWithLeastPossibilities *Tile = nil
		// fmt.Println("Finding tile with least possibilities")
		for y := range m.MaxY + 1 {
			for x := range m.MaxX + 1 {
				tile := m.Tiles[image.Pt(x, y)]
				// fmt.Printf("tile at %s with char %s has %d possible-chars\n", tile.Location.String(), tile.Char, len(tile.PossibleChars))
				if tile.IsUnknown() && (tileWithLeastPossibilities == nil || len(tileWithLeastPossibilities.PossibleChars) > len(tile.PossibleChars)) {
					// fmt.Println("This tile has the least possibilities for now")
					tileWithLeastPossibilities = tile
				}
			}
		}

		// fmt.Printf("Start guessing with tile at location: %s\n", tileWithLeastPossibilities.Location.String())
		var snapshot Mainboard
		for _, possibleChar := range tileWithLeastPossibilities.PossibleChars {
			snapshot = m.DeepCopy()
			fmt.Printf("possibleChar for tile at %s: %s; trying in mainboard-%d\n", tileWithLeastPossibilities.Location.String(), possibleChar, snapshot.nested)
			if err := snapshot.SetTileChar(tileWithLeastPossibilities.Location, possibleChar); err == nil {
				upRightDownLeft := []image.Point{
					image.Pt(0, -1),
					image.Pt(1, 0),
					image.Pt(0, 1),
					image.Pt(-1, 0),
				}

				var isValid bool = true
				for _, vector := range upRightDownLeft {
					if nextTile, ok := snapshot.Tiles[tileWithLeastPossibilities.Location.Add(vector)]; ok {
						if err := nextTile.FindPossibleChars(); err != nil {
							// fmt.Printf("nextTile at %s has no PossibleChars left; error: %v\n", nextTile.Location.String(), err.Error())
							isValid = false
						}
					}
				}
				if isValid {
					if filledMainboard, err := FillComplete(snapshot); err == nil {
						return filledMainboard, nil
					}
				}
				// } else {
				// fmt.Printf("Tile at %s can't contain %s; err.Error(): %v\n", tileWithLeastPossibilities.Location.String(), possibleChar, err.Error())
			}
		}

		return Mainboard{}, fmt.Errorf("Tile-possible value all lead to invalid boards")
	}

	return m, nil
}

func DeduceValuesAllTiles(m *Mainboard) error {
	var isUpdated bool = true

	for isUpdated {
		isUpdated = false

		for _, tile := range m.Tiles {
			isTileUpdated, err := tile.DeductValue(m)
			if err != nil {
				return err
			}
			if isTileUpdated {
				isUpdated = true
			}
		}
	}

	return nil
}

func ParseInput(lines []string) Mainboard {
	var mainboard Mainboard = Mainboard{
		nested: 1,
		Tiles:  make(map[image.Point]*Tile),
		MaxX:   len(lines[0]) - 1,
		MaxY:   len(lines) - 1,
	}

	// Initialize the mainboard with empty tiles
	for y, line := range lines {
		for x := range strings.Split(line, "") {
			loc := image.Pt(x, y)

			tile := Tile{
				Location:           loc,
				Char:               ".",
				Group:              0,
				OptionalPortsValue: 15,
				RequiredPortsValue: 0,
			}

			mainboard.Tiles[loc] = &tile
		}
	}

	for y, line := range lines {
		for x, char := range strings.Split(line, "") {
			loc := image.Pt(x, y)

			mainboard.SetTileChar(loc, char)
		}
	}

	// Block the optional ports at the edges
	for y := range mainboard.MaxY + 1 {
		tileLeft := mainboard.Tiles[image.Pt(0, y)]
		tileRight := mainboard.Tiles[image.Pt(mainboard.MaxX, y)]

		tileLeft.OptionalPortsValue ^= int(DirectionLeft)
		tileRight.OptionalPortsValue ^= int(DirectionRight)
	}
	for x := range mainboard.MaxX + 1 {
		tileTop := mainboard.Tiles[image.Pt(x, 0)]
		tileBottom := mainboard.Tiles[image.Pt(x, mainboard.MaxY)]

		tileTop.OptionalPortsValue ^= int(DirectionUp)
		tileBottom.OptionalPortsValue ^= int(DirectionDown)
	}

	return mainboard
}

func intersect(s1 []string, s2 []string) []string {
	var i []string = make([]string, 0)

	for _, item := range s1 {
		if slices.Contains(s2, item) {
			i = append(i, item)
		}
	}

	return i
}

func solve(filePath string) {
	lines := utils.ReadFileAsLines(filePath)
	mainboard := ParseInput(lines)
	DeduceValuesAllTiles(&mainboard)

	filledMainboard, _ := FillComplete(mainboard)

	fmt.Printf("mainboard.PrintTimeMs(): %v\n", mainboard.PrintTimeMs())
	fmt.Printf("filledMainboard.PrintTimeMs(): %v\n", filledMainboard.PrintTimeMs())
}

func init() {
	runner.Register(Day, solve)
}
