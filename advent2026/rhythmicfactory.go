package advent2026

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

const (
	maxMicrowaveButtonPresses = 3
	maxMicrowaveDisplayValue  = 9999 // the screen only shows four digits
	unlimitedPresses          = -1
	unlimitedDisplay          = 0
)

var microwaveButtonPattern = regexp.MustCompile(`\[([^\]]+)\]`)

// microwaveButton applies a button press to the displayed value. The boolean
// is false when the press isn't possible (e.g. dividing by zero).
type microwaveButton func(value int) (int, bool)

func parseMicrowaveButton(raw string) (microwaveButton, error) {
	switch {
	case raw == "oct":
		return func(value int) (int, bool) {
			octal, err := strconv.Atoi(strconv.FormatInt(int64(value), 8))
			return octal, err == nil
		}, nil
	case raw == "bksp":
		return func(value int) (int, bool) { return value / 10, true }, nil
	case strings.Contains(raw, "->"):
		from, to, _ := strings.Cut(raw, "->")

		return func(value int) (int, bool) {
			replaced := strings.ReplaceAll(strconv.Itoa(value), from, to)
			result, err := strconv.Atoi(replaced)
			return result, err == nil
		}, nil
	case strings.HasPrefix(raw, "*"):
		factor, err := strconv.Atoi(raw[1:])
		if err != nil {
			return nil, fmt.Errorf("bad multiply button %q: %w", raw, err)
		}

		return func(value int) (int, bool) { return value * factor, true }, nil
	case strings.HasPrefix(raw, "/"):
		divisor, err := strconv.Atoi(raw[1:])
		if err != nil {
			return nil, fmt.Errorf("bad divide button %q: %w", raw, err)
		}

		return func(value int) (int, bool) {
			if divisor == 0 {
				return 0, false
			}

			return value / divisor, true
		}, nil
	default:
		if _, err := strconv.Atoi(raw); err != nil {
			return nil, fmt.Errorf("unknown button %q", raw)
		}

		return func(value int) (int, bool) {
			if value == 0 {
				result, err := strconv.Atoi(raw)
				return result, err == nil
			}

			result, err := strconv.Atoi(strconv.Itoa(value) + raw)
			return result, err == nil
		}, nil
	}
}

func parseMicrowaveButtons(r io.Reader) ([]microwaveButton, error) {
	input, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	var buttons []microwaveButton

	for _, match := range microwaveButtonPattern.FindAllStringSubmatch(string(input), -1) {
		button, err := parseMicrowaveButton(match[1])
		if err != nil {
			return nil, err
		}

		buttons = append(buttons, button)
	}

	return buttons, nil
}

// reachableMicrowaveValues expands outward from 0. maxPresses of
// unlimitedPresses runs until nothing new appears; a maxValue above
// unlimitedDisplay makes any press that would exceed it do nothing.
func reachableMicrowaveValues(buttons []microwaveButton, maxPresses, maxValue int) map[int]struct{} {
	reached := map[int]struct{}{0: {}}
	frontier := []int{0}

	for press := 0; len(frontier) > 0 && (maxPresses == unlimitedPresses || press < maxPresses); press++ {
		var next []int

		for _, value := range frontier {
			for _, button := range buttons {
				result, ok := button(value)
				if !ok || (maxValue > unlimitedDisplay && result > maxValue) {
					continue
				}

				if _, seen := reached[result]; !seen {
					reached[result] = struct{}{}
					next = append(next, result)
				}
			}
		}

		frontier = next
	}

	return reached
}

func SumReachableMicrowaveValues(r io.Reader) (int, error) {
	buttons, err := parseMicrowaveButtons(r)
	if err != nil {
		return 0, err
	}

	var sum int

	for value := range reachableMicrowaveValues(buttons, maxMicrowaveButtonPresses, unlimitedDisplay) {
		sum += value
	}

	return sum, nil
}

// SumAllReachableMicrowaveValues sums every value reachable with any number of
// presses on a screen that only displays four digits.
func SumAllReachableMicrowaveValues(r io.Reader) (int, error) {
	buttons, err := parseMicrowaveButtons(r)
	if err != nil {
		return 0, err
	}

	var sum int

	for value := range reachableMicrowaveValues(buttons, unlimitedPresses, maxMicrowaveDisplayValue) {
		sum += value
	}

	return sum, nil
}
