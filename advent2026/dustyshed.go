package advent2026

import (
	"bufio"
	"io"
	"sort"
	"strconv"
	"strings"
)

func ProductOfThreeMostCommonIDs(r io.Reader) (int, error) {
	return productOfThreeIDsByFrequency(r, true)
}

func ProductOfThreeLeastCommonIDs(r io.Reader) (int, error) {
	return productOfThreeIDsByFrequency(r, false)
}

func productOfThreeIDsByFrequency(r io.Reader, mostCommon bool) (int, error) {
	counts := map[int]int{}

	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		id, err := strconv.Atoi(line)
		if err != nil {
			return 0, err
		}

		counts[id]++
	}

	if err := scanner.Err(); err != nil {
		return 0, err
	}

	ids := make([]int, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}

	sort.Slice(ids, func(i, j int) bool {
		if counts[ids[i]] != counts[ids[j]] {
			if mostCommon {
				return counts[ids[i]] > counts[ids[j]]
			}
			return counts[ids[i]] < counts[ids[j]]
		}
		return ids[i] > ids[j]
	})

	if len(ids) > 3 {
		ids = ids[:3]
	}

	product := 1
	for _, id := range ids {
		product *= id
	}

	return product, nil
}
