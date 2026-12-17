package advent2026_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/advent2026"
)

func TestSumReachableMicrowaveValues(t *testing.T) {
	given := strings.NewReader(`[9] [*9] [/2] [1->9] [oct] [bksp]`)

	expected := 4268

	actual, err := advent2026.SumReachableMicrowaveValues(given)
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}

func TestSumAllReachableMicrowaveValues(t *testing.T) {
	given := strings.NewReader(`[9] [*9] [/2] [1->9] [oct] [bksp]`)

	expected := 35332647

	actual, err := advent2026.SumAllReachableMicrowaveValues(given)
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}
