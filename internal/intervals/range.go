package intervals

import (
	"sort"
	"strconv"
	"strings"
)

type RangeGroup []Range

func (r RangeGroup) Contains(value int64) bool {
	for _, rng := range r {
		if rng.Contains(value) {
			return true
		}
	}

	return false
}

func (g RangeGroup) normalize() RangeGroup {
	if len(g) == 0 {
		return g
	}

	ranges := make(RangeGroup, len(g))
	copy(ranges, g)

	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i].Start < ranges[j].Start
	})

	merged := ranges[:0]
	for _, r := range ranges {
		if r.End < r.Start {
			continue
		}

		n := len(merged)
		if n == 0 {
			merged = append(merged, r)
			continue
		}

		last := &merged[n-1]
		// Ranges are inclusive, sorted by start, so r overlaps last when
		// r.Start <= last.End. They can also touch with no integer between them
		// (0-4 then 5-9), which should merge too: that is r.Start == last.End+1.
		// Both cases are r.Start <= last.End+1, written as r.Start-1 <= last.End
		// because last.End+1 would overflow when last.End is MaxInt64.
		if r.Start-1 <= last.End {
			if r.End > last.End {
				last.End = r.End
			}
		} else {
			merged = append(merged, r)
		}
	}

	return merged
}

func (r RangeGroup) Size() int {
	normalized := r.normalize()

	var total int
	for _, r := range normalized {
		total += r.Size()
	}
	return total
}

type Range struct {
	Start, End int64
}

func (r Range) Overlaps(other Range) bool {
	return r.Start <= other.End && other.Start <= r.End
}

func (r Range) ContainsRange(other Range) bool {
	return r.Start <= other.Start && r.End >= other.End
}

func (r Range) Iter() <-chan int64 {
	ch := make(chan int64)
	go func() {
		for i := r.Start; i <= r.End; i++ {
			ch <- i
		}
		close(ch)
	}()
	return ch
}

func (r Range) Contains(value int64) bool {
	return value >= r.Start && value <= r.End
}

func (r Range) Size() int {
	if r.End < r.Start {
		return 0
	}
	return int(r.End - r.Start + 1)
}

func ParseRange(s string) Range {
	parts := strings.Split(s, "-")
	start, _ := strconv.ParseInt(parts[0], 10, 64)
	end, _ := strconv.ParseInt(parts[1], 10, 64)

	return Range{Start: start, End: end}
}

// Normalized is the group sorted and with overlapping ranges merged.
func (g RangeGroup) Normalized() RangeGroup {
	return g.normalize()
}

// Within is the part of the group that lies inside the given range.
func (g RangeGroup) Within(bounds Range) RangeGroup {
	var within RangeGroup

	for _, r := range g {
		clipped := Range{Start: max(r.Start, bounds.Start), End: min(r.End, bounds.End)}

		if clipped.End >= clipped.Start {
			within = append(within, clipped)
		}
	}

	return within
}

// Without is the part of the group that lies outside the given range.
func (g RangeGroup) Without(excluded Range) RangeGroup {
	var remaining RangeGroup

	for _, r := range g {
		if !r.Overlaps(excluded) {
			remaining = append(remaining, r)
			continue
		}

		if r.Start < excluded.Start {
			remaining = append(remaining, Range{Start: r.Start, End: excluded.Start - 1})
		}

		if r.End > excluded.End {
			remaining = append(remaining, Range{Start: excluded.End + 1, End: r.End})
		}
	}

	return remaining
}
