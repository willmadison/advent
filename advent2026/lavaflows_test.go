package advent2026_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/advent2026"
	"github.com/willmadison/advent/internal/location"
)

func TestFindLocation(t *testing.T) {
	given := strings.NewReader(`A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`)

	expected := location.Point{X: 10185, Y: 13797}

	actual, err := advent2026.FindLocation(given, "SHOVEL")
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}

func TestSolveLocation(t *testing.T) {
	t.Run("forward only instructions", func(t *testing.T) {
		given := strings.NewReader(`A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`)

		actual, err := advent2026.SolveLocation(given, "SHOVEL")
		assert.Nil(t, err)

		assert.Equal(t, location.Point{X: 10185, Y: 13797}, actual)
	})

	t.Run("works backwards from a midpoint", func(t *testing.T) {
		given := strings.NewReader(`M is at 10,20
A is at 4,8
M is between A and B`)

		actual, err := advent2026.SolveLocation(given, "B")
		assert.Nil(t, err)

		assert.Equal(t, location.Point{X: 16, Y: 32}, actual)
	})

	t.Run("contradictory instructions", func(t *testing.T) {
		given := strings.NewReader(`A is at 0,0
C is at 10,10
B is between A and D
B is between C and D`)

		// B = (A+D)/2 and B = (C+D)/2 can only both hold if A = C.
		_, err := advent2026.SolveLocation(given, "D")
		assert.NotNil(t, err)
	})

	t.Run("underdetermined", func(t *testing.T) {
		given := strings.NewReader(`A is at 0,0
B is +3,+4 from C`)

		_, err := advent2026.SolveLocation(given, "B")
		assert.NotNil(t, err)
	})
}
