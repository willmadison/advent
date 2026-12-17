package advent2026_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/advent2026"
)

func TestTotalBarcodePrinterInstructions(t *testing.T) {
	tests := []struct {
		barcode  string
		expected int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
	}

	for _, tt := range tests {
		t.Run(tt.barcode, func(t *testing.T) {
			actual, err := advent2026.TotalBarcodePrinterInstructions(strings.NewReader(tt.barcode))
			assert.Nil(t, err)

			assert.Equal(t, tt.expected, actual)
		})
	}

	t.Run("all barcodes", func(t *testing.T) {
		given := strings.NewReader(`rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`)

		actual, err := advent2026.TotalBarcodePrinterInstructions(given)
		assert.Nil(t, err)

		assert.Equal(t, 16, actual)
	})
}

func TestMinInstructionsForGiantBarcode(t *testing.T) {
	given := strings.NewReader(`rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`)

	actual, err := advent2026.MinInstructionsForGiantBarcode(given)
	assert.Nil(t, err)

	assert.Equal(t, 16, actual)
}
