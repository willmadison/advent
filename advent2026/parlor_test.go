package advent2026_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/advent2026"
)

func TestDeduceTraces(t *testing.T) {
	tests := []struct {
		name     string
		given    string
		expected string
	}{
		{
			"small",
			`...#..
......
F...F.
L..7..
......
...#..`,
			`F-7#F7
L.....
F..JF.
L..7..
F.....
L-J#LJ`,
		},
		{
			"larger",
			`..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`,
			`F7F-.....7
|||F..|L..
..||FJL-..
...LJF-..J
L..7#L..-7
F..JF-.F7|
|F7#L..|||
|||F...JLJ
||||..---7
LJLJL----J`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := advent2026.DeduceTraces(strings.NewReader(tt.given))
			assert.Nil(t, err)

			assert.Equal(t, tt.expected, strings.Join(actual, "\n"))
		})
	}
}

func TestPrintTime(t *testing.T) {
	tests := []struct {
		name     string
		given    string
		expected int
	}{
		{
			"small",
			`...#..
......
F...F.
L..7..
......
...#..`,
			290521,
		},
		{
			"tiny",
			`F-7
|#|
L-J`,
			50104,
		},
		{
			"larger",
			`..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`,
			1853455,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := advent2026.PrintTime(strings.NewReader(tt.given))
			assert.Nil(t, err)

			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestRepairTraces(t *testing.T) {
	tests := []struct {
		name         string
		given        string
		expected     string
		expectedTime int
	}{
		{
			"small",
			`...#..
......
F...F.
L..7..
......
...#..`,
			`F-7#F7
L7|FJ|
FJLJFJ
L7F7L7
FJ|L7|
L-J#LJ`,
			662985,
		},
		{
			"larger",
			`..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`,
			`F7F-7F7F-7
|||FJ||L7|
||||FJL-J|
|LJLJF---J
L--7#L---7
F--JF-7F7|
|F7#L7||||
|||F7|LJLJ
|||||L---7
LJLJL----J`,
			2663193,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repaired, err := advent2026.RepairTraces(strings.NewReader(tt.given))
			assert.Nil(t, err)

			assert.Equal(t, tt.expected, strings.Join(repaired, "\n"))

			printTime, err := advent2026.PrintTimeOfRepairedBoard(strings.NewReader(tt.given))
			assert.Nil(t, err)

			assert.Equal(t, tt.expectedTime, printTime)
		})
	}
}
