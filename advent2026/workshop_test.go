package advent2026_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/advent2026"
)

const workshopSample = `Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##


Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##


Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##


Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##
`

func TestShortestWorkshopCrossing(t *testing.T) {
	tests := []struct {
		expansions int
		expected   int
	}{
		{0, 40},
		{8, 19472200},
	}

	for _, tt := range tests {
		actual, err := advent2026.ShortestWorkshopCrossing(strings.NewReader(workshopSample), tt.expansions)
		assert.Nil(t, err)

		assert.Equal(t, tt.expected, actual, "%d expansions", tt.expansions)
	}
}
