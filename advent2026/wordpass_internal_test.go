package advent2026

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// letterAt must agree with actually building the extended string.
func TestLetterAtMatchesSimulation(t *testing.T) {
	for _, seed := range []string{"abcde", "vpfbcgqd", "xy", "qwertyuiop"} {
		extended, err := extendString(seed, 5000)
		assert.Nil(t, err)

		for position, expected := range extended {
			actual, err := letterAt(seed, int64(position))
			assert.Nil(t, err)

			if !assert.Equal(t, expected, actual, "seed %s position %d", seed, position) {
				return
			}
		}
	}
}
