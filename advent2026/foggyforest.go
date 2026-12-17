package advent2026

import (
	"bufio"
	"io"
	"strings"

	"github.com/willmadison/advent/internal/location"
)

func parseTreeLocales(r io.Reader) (trees map[location.Coordinate]struct{}, dimensions location.Coordinate, err error) {
	trees = map[location.Coordinate]struct{}{}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024)

	var row int

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		for col, v := range line {
			if v == '#' {
				trees[location.Coordinate{Row: row, Col: col}] = struct{}{}
			}
		}

		dimensions.Col = max(dimensions.Col, len(line))
		row++
	}

	dimensions.Row = row

	return trees, dimensions, scanner.Err()
}

// CountTreeSquares counts the grid-aligned squares whose four corners are all trees.
func CountTreeSquares(r io.Reader) (int, error) {
	trees, dimensions, err := parseTreeLocales(r)
	if err != nil {
		return 0, err
	}

	hasTree := func(c location.Coordinate) bool {
		_, present := trees[c]
		return present
	}

	squares := 0

	for topLeft := range trees {
		// k is the side length of the square hanging off this top-left corner.
		for k := 1; ; k++ {
			bottomRight := location.Coordinate{Row: topLeft.Row + k, Col: topLeft.Col + k}

			if !bottomRight.InBounds(dimensions.Row, dimensions.Col) {
				break
			}

			topRight := location.Coordinate{Row: topLeft.Row, Col: topLeft.Col + k}
			bottomLeft := location.Coordinate{Row: topLeft.Row + k, Col: topLeft.Col}

			if hasTree(topRight) && hasTree(bottomLeft) && hasTree(bottomRight) {
				squares++
			}
		}
	}

	return squares, nil
}

// CountRotatedTreeSquares counts the squares, at any rotation, whose four
// corners are all trees.
func CountRotatedTreeSquares(r io.Reader) (int, error) {
	trees, _, err := parseTreeLocales(r)
	if err != nil {
		return 0, err
	}

	locales := make([]location.Coordinate, 0, len(trees))
	for tree := range trees {
		locales = append(locales, tree)
	}

	hasTree := func(p location.Point) bool {
		_, present := trees[location.Coordinate{Row: p.X, Col: p.Y}]
		return present
	}

	// Treat every ordered pair of trees as one directed edge of a square and
	// look for the other two corners on a fixed (clockwise) side of it. Each
	// square has four such directed edges, so it is found exactly four times.
	var found int

	for _, from := range locales {
		for _, to := range locales {
			if from == to {
				continue
			}

			edge := to.Delta(from)

			side := location.Point{X: edge.Row, Y: edge.Col}
			side.Rotate90(location.Clockwise)

			start := location.Point{X: from.Row, Y: from.Col}
			end := location.Point{X: to.Row, Y: to.Col}

			if hasTree(start.Add(side)) && hasTree(end.Add(side)) {
				found++
			}
		}
	}

	return found / 4, nil
}
