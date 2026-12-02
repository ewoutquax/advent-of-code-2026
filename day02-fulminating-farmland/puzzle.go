package day02fulminatingfarmland

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

const Day string = "02"

type (
	Waypoint uint
	Robot    struct {
		CurrentWaypoint Waypoint
		Distance        int
	}
)

const (
	WaypointRed Waypoint = iota + 1
	WaypointOrange
	WaypointYellow
	WaypointGreen
	WaypointBlue
	WaypointViolet
)

func (r *Robot) MoveToWaypoint(w Waypoint) {
	if w <= r.CurrentWaypoint {
		r.Distance += 6
	}

	r.Distance += int(w - r.CurrentWaypoint)
	r.CurrentWaypoint = w
}

func ParseInput(line string) []Waypoint {
	var waypoints []Waypoint = make([]Waypoint, len(line))

	for idx, char := range strings.Split(line, "") {
		waypoints[idx] = convToWaypoint(char)
	}

	return waypoints
}

func InitRobot() Robot {
	return Robot{
		CurrentWaypoint: WaypointRed,
		Distance:        0,
	}
}

func CalculateDistance(waypoints []Waypoint) int {
	robot := InitRobot()

	for _, waypoint := range waypoints {
		robot.MoveToWaypoint(waypoint)
	}

	return robot.Distance
}

func MaxDistance(waypoints []Waypoint) int {
	slices.SortFunc(waypoints, func(i, j Waypoint) int {
		if i == WaypointRed {
			return -1
		}
		if j == WaypointRed {
			return 1
		}

		return int(j - i)
	})

	return CalculateDistance(waypoints)
}

func convToWaypoint(s string) Waypoint {
	return map[string]Waypoint{
		"r": WaypointRed,
		"o": WaypointOrange,
		"y": WaypointYellow,
		"g": WaypointGreen,
		"b": WaypointBlue,
		"v": WaypointViolet,
	}[s]
}

func solve(filePath string) {
	line := utils.ReadFileAsLine(filePath)

	waypoints := ParseInput(line)
	fmt.Printf("CalculateDistance(waypoints): %v\n", CalculateDistance(waypoints))
	fmt.Printf("MaxDistance(waypoints): %v\n", MaxDistance(waypoints))
}

func init() {
	runner.Register(Day, solve)
}
