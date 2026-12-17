package intervals_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/internal/intervals"
)

func TestRangeGroupWithin(t *testing.T) {
	group := intervals.RangeGroup{{Start: 0, End: 10}, {Start: 20, End: 30}}

	assert.Equal(t, intervals.RangeGroup{{Start: 5, End: 10}, {Start: 20, End: 22}}, group.Within(intervals.Range{Start: 5, End: 22}))
	assert.Empty(t, group.Within(intervals.Range{Start: 11, End: 19}))
}

func TestRangeGroupWithout(t *testing.T) {
	group := intervals.RangeGroup{{Start: 0, End: 10}, {Start: 20, End: 30}}

	assert.Equal(t, intervals.RangeGroup{{Start: 0, End: 4}, {Start: 23, End: 30}}, group.Without(intervals.Range{Start: 5, End: 22}))
	assert.Equal(t, group, group.Without(intervals.Range{Start: 11, End: 19}))
	assert.Empty(t, group.Without(intervals.Range{Start: -5, End: 40}))
}

func TestRangeGroupNormalized(t *testing.T) {
	group := intervals.RangeGroup{{Start: 5, End: 8}, {Start: 0, End: 6}, {Start: 20, End: 21}, {Start: 9, End: 12}}

	// 0-6 and 5-8 overlap, and 9-12 sits right next to 8
	assert.Equal(t, intervals.RangeGroup{{Start: 0, End: 12}, {Start: 20, End: 21}}, group.Normalized())
}
