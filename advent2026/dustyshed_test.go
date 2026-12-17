package advent2026_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/advent2026"
)

const dustyShedSample = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestProductOfThreeMostCommonIDs(t *testing.T) {
	given := strings.NewReader(dustyShedSample)

	expected := 186276

	actual, err := advent2026.ProductOfThreeMostCommonIDs(given)
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}

func TestProductOfThreeLeastCommonIDs(t *testing.T) {
	given := strings.NewReader(dustyShedSample)

	expected := 193050

	actual, err := advent2026.ProductOfThreeLeastCommonIDs(given)
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}
