package advent2026_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/advent2026"
)

func TestGeneratePassword(t *testing.T) {
	given := strings.NewReader(`Seed: abcde
Password start: 60
Password length: 8`)

	expected := "dceacbed"

	actual, err := advent2026.GeneratePassword(given)
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}

func TestGeneratePasswordWithOffset(t *testing.T) {
	given := strings.NewReader(`Seed: abcde
Password start: 60
Password length: 8`)

	expected := "edebcaac"

	actual, err := advent2026.GeneratePasswordWithOffset(given)
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}
