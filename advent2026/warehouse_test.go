package advent2026_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/advent2026"
)

const warehouseSample = `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`

func TestLocateItem(t *testing.T) {
	given := strings.NewReader(warehouseSample)

	expected := 3545

	actual, err := advent2026.LocateItem(given, 2026)
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}

func TestCountLocationsForItem(t *testing.T) {
	expected := 40

	actual, err := advent2026.CountLocationsForItem(strings.NewReader(warehouseSample), 2026)
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}

// working backwards must agree with simply running the program on every start
func TestCountLocationsForItemMatchesBruteForce(t *testing.T) {
	for _, item := range []int{2026, 3545, 0, 100, -500} {
		var expected int

		for location := -5000; location <= 10000; location++ {
			program := strings.NewReader(warehouseSample)

			// LocateItem starts the accumulator at its argument
			result, err := advent2026.LocateItem(program, location)
			assert.Nil(t, err)

			if result == item {
				expected++
			}
		}

		actual, err := advent2026.CountLocationsForItem(strings.NewReader(warehouseSample), item)
		assert.Nil(t, err)

		assert.Equal(t, expected, actual, "item %d", item)
	}
}
