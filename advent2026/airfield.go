package advent2026

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/willmadison/advent/internal/containers"
	"github.com/willmadison/advent/internal/location"
)

type lightGrid map[int]map[int]struct{}

func (g lightGrid) connect(a, b int) {
	for _, pair := range [][2]int{{a, b}, {b, a}} {
		if g[pair[0]] == nil {
			g[pair[0]] = map[int]struct{}{}
		}

		g[pair[0]][pair[1]] = struct{}{}
	}
}

func parseLightGrid(r io.Reader) (lightGrid, error) {
	grid := lightGrid{}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		rawLight, rawConnections, found := strings.Cut(line, "-")
		if !found {
			return nil, fmt.Errorf("malformed connection %q", line)
		}

		light, err := strconv.Atoi(rawLight)
		if err != nil {
			return nil, err
		}

		if grid[light] == nil {
			grid[light] = map[int]struct{}{}
		}

		for _, rawOther := range strings.Split(rawConnections, ",") {
			other, err := strconv.Atoi(strings.TrimSpace(rawOther))
			if err != nil {
				return nil, err
			}

			grid.connect(light, other)
		}
	}

	return grid, scanner.Err()
}

func (g lightGrid) distancesFrom(start int) map[int]int {
	distances := map[int]int{start: 0}

	queue := containers.NewQueue[int]()
	queue.Enqueue(start)

	for queue.Size() > 0 {
		light, _ := queue.Dequeue()

		for neighbor := range g[light] {
			if _, seen := distances[neighbor]; !seen {
				distances[neighbor] = distances[light] + 1
				queue.Enqueue(neighbor)
			}
		}
	}

	return distances
}

// lightLayout holds each light's distance from two adjacent corners of the
// (square) grid, which is enough to pin down every light's position.
type lightLayout struct {
	fromCorner, fromAdjacentCorner map[int]int
	side                           int // distance between adjacent corners (N-1)
}

// layOutLights finds the corners (the only lights with two connections) and
// measures every light from one of them and from its nearest other corner,
// which is its neighbor along the grid's edge.
func layOutLights(grid lightGrid) (lightLayout, error) {
	var corners []int

	for light, connections := range grid {
		if len(connections) == 2 {
			corners = append(corners, light)
		}
	}

	if len(corners) != 4 {
		return lightLayout{}, fmt.Errorf("expected 4 corners, found %d", len(corners))
	}

	slices.Sort(corners)

	fromCorner := grid.distancesFrom(corners[0])

	others := slices.Clone(corners[1:])
	slices.SortFunc(others, func(a, b int) int { return fromCorner[a] - fromCorner[b] })

	adjacentCorner := others[0]

	return lightLayout{
		fromCorner:         fromCorner,
		fromAdjacentCorner: grid.distancesFrom(adjacentCorner),
		side:               fromCorner[adjacentCorner],
	}, nil
}

// FindMiddleLight finds the light in the center of the (odd-sided, square)
// grid: the one light that sits a full side-length away from two adjacent
// corners.
func FindMiddleLight(r io.Reader) (int, error) {
	grid, err := parseLightGrid(r)
	if err != nil {
		return 0, err
	}

	layout, err := layOutLights(grid)
	if err != nil {
		return 0, err
	}

	middle, found := 0, false

	for light := range grid {
		if layout.fromCorner[light] == layout.side && layout.fromAdjacentCorner[light] == layout.side {
			if found {
				return 0, errors.New("grid has no single middle light")
			}

			middle, found = light, true
		}
	}

	if !found {
		return 0, errors.New("grid has no middle light")
	}

	return middle, nil
}

// LocateLight orients the grid so the anchor lights land on their required
// coordinates (flipping and rotating as needed) and returns where the target
// light ends up.
func LocateLight(r io.Reader, anchors map[int]location.Point, target int) (location.Point, error) {
	grid, err := parseLightGrid(r)
	if err != nil {
		return location.Point{}, err
	}

	layout, err := layOutLights(grid)
	if err != nil {
		return location.Point{}, err
	}

	// With the first corner at (0,0) and its neighbor corner at (side,0), a
	// light's distances to them (dA, dB) give its position directly.
	position := func(light int) location.Point {
		dA, dB := layout.fromCorner[light], layout.fromAdjacentCorner[light]

		return location.Point{X: (dA - dB + layout.side) / 2, Y: (dA + dB - layout.side) / 2}
	}

	if _, present := grid[target]; !present {
		return location.Point{}, fmt.Errorf("no light %d", target)
	}

	for light := range anchors {
		if _, present := grid[light]; !present {
			return location.Point{}, fmt.Errorf("no light %d", light)
		}
	}

	var (
		located  location.Point
		matching int
	)

	// Try each of the eight ways to flip/rotate the grid.
	for _, swap := range []bool{false, true} {
		for _, signX := range []int{1, -1} {
			for _, signY := range []int{1, -1} {
				orient := func(p location.Point) location.Point {
					if swap {
						p.X, p.Y = p.Y, p.X
					}

					return location.Point{X: signX * p.X, Y: signY * p.Y}
				}

				fits := true

				var offset location.Point

				first := true

				for light, want := range anchors {
					oriented := orient(position(light))
					delta := location.Point{X: want.X - oriented.X, Y: want.Y - oriented.Y}

					if first {
						offset, first = delta, false
					} else if delta != offset {
						fits = false
						break
					}
				}

				if !fits {
					continue
				}

				result := orient(position(target)).Add(offset)

				if matching == 0 || result != located {
					matching++
				}

				located = result
			}
		}
	}

	if matching == 0 {
		return location.Point{}, errors.New("no orientation places the anchor lights correctly")
	}

	if matching > 1 {
		return location.Point{}, errors.New("anchor lights don't pin down a single orientation")
	}

	return located, nil
}
