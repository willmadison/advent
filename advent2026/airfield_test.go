package advent2026_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/advent2026"
	"github.com/willmadison/advent/internal/location"
)

func TestFindMiddleLight(t *testing.T) {
	given := strings.NewReader(`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`)

	expected := 6

	actual, err := advent2026.FindMiddleLight(given)
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}

func TestLocateLight(t *testing.T) {
	given := strings.NewReader(`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`)

	anchors := map[int]location.Point{
		1: {X: 11, Y: 20},
		2: {X: 10, Y: 22},
		3: {X: 12, Y: 20},
	}

	expected := location.Point{X: 12, Y: 22}

	actual, err := advent2026.LocateLight(given, anchors, 7)
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}
