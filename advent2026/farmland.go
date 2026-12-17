package advent2026

import (
	"fmt"
	"io"
	"strings"
	"unicode"
)

const waypointColors = "roygbv"

func WaypointDistance(r io.Reader) (int, error) {
	program, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}

	position := 0 // the robot starts on a red waypoint
	total := 0

	for _, c := range string(program) {
		if unicode.IsSpace(c) {
			continue
		}

		target := strings.IndexRune(waypointColors, c)
		if target < 0 {
			return 0, fmt.Errorf("unknown waypoint color %q", c)
		}

		total += waypointTravel(position, target)
		position = target
	}

	return total, nil
}

// waypointTravel is the distance from one color index to the very next
// waypoint of the target color (a full lap when they are the same color).
func waypointTravel(from, to int) int {
	n := len(waypointColors)

	distance := (to - from + n) % n
	if distance == 0 {
		distance = n
	}

	return distance
}

// MaxWaypointDistance rearranges the program so every instruction is the
// remaining one that moves the robot furthest, and returns the total distance.
func MaxWaypointDistance(r io.Reader) (int, error) {
	program, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}

	remaining := make([]int, len(waypointColors))

	for _, c := range string(program) {
		if unicode.IsSpace(c) {
			continue
		}

		color := strings.IndexRune(waypointColors, c)
		if color < 0 {
			return 0, fmt.Errorf("unknown waypoint color %q", c)
		}

		remaining[color]++
	}

	position := 0
	total := 0

	for {
		best, bestDistance := -1, 0

		for color, count := range remaining {
			if count == 0 {
				continue
			}

			if d := waypointTravel(position, color); d > bestDistance {
				best, bestDistance = color, d
			}
		}

		if best < 0 {
			return total, nil
		}

		remaining[best]--
		total += bestDistance
		position = best
	}
}
