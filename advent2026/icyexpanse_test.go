package advent2026_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/advent2026"
)

const icyExpanseSample = `###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################

#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################

#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`

func TestProductOfMinRobotInstructions(t *testing.T) {
	expected := 48384

	actual, err := advent2026.ProductOfMinRobotInstructions(strings.NewReader(icyExpanseSample))
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}

func TestProductOfMinBroadcastInstructions(t *testing.T) {
	expected := 21 * 16 * 34

	actual, err := advent2026.ProductOfMinBroadcastInstructions(strings.NewReader(icyExpanseSample))
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}
