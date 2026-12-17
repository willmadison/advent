package advent2026_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/advent2026"
)

func TestWaypointDistance(t *testing.T) {
	tests := []struct {
		program  string
		expected int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			actual, err := advent2026.WaypointDistance(strings.NewReader(tt.program))
			assert.Nil(t, err)

			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestMaxWaypointDistance(t *testing.T) {
	tests := []struct {
		program  string
		expected int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			actual, err := advent2026.MaxWaypointDistance(strings.NewReader(tt.program))
			assert.Nil(t, err)

			assert.Equal(t, tt.expected, actual)
		})
	}
}
