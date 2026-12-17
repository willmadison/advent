package advent2026_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/advent2026"
)

func TestCountTreeSquares(t *testing.T) {
	tests := []struct {
		name     string
		given    string
		expected int
	}{
		{"one", "#...#\n.....\n.....\n.....\n#...#", 1},
		{"one offset", ".#..#\n.....\n.....\n.#..#\n.....", 1},
		{"one block", ".....\n.....\n.##..\n.##..\n.....", 1},
		{"one busy", "#.###\n.##.#\n##.##\n.#.#.\n.##.#", 1},
		{"two", "#..#\n.##.\n.##.\n#..#", 2},
		{"two sparse", "#...#\n.....\n..#.#\n.....\n#.#.#", 2},
		{"two offset", "#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#", 2},
		{"two small", ".##..\n.##.#\n.....\n#.##.\n..##.", 2},
		{"five", "#.#.#\n.....\n#.#.#\n.....\n#.#.#", 5},
		{"thirty", "#####\n#####\n#####\n#####\n#####", 30},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := advent2026.CountTreeSquares(strings.NewReader(tt.given))
			assert.Nil(t, err)

			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestCountRotatedTreeSquares(t *testing.T) {
	tests := []struct {
		name     string
		given    string
		expected int
	}{
		{"axis aligned", "#...#\n.....\n.....\n.....\n#...#", 1},
		{"tilted", ".#...\n....#\n.....\n#....\n...#.", 1},
		{"diamond", "..#..\n.....\n#...#\n.....\n..#..", 1},
		{"tilted large", "....#..\n.......\n#......\n.......\n......#\n.......\n..#....", 1},
		{"six grid", "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#", 6},
		{"six scattered", "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..", 6},
		{"five", "#.###\n.##.#\n##.##\n.#.#.\n.##.#", 5},
		{"one ninety six", strings.TrimSpace(strings.Repeat("#######\n", 7)), 196},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := advent2026.CountRotatedTreeSquares(strings.NewReader(tt.given))
			assert.Nil(t, err)

			assert.Equal(t, tt.expected, actual)
		})
	}
}
