package advent2026

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/willmadison/advent/internal/intervals"
)

var (
	addInstructionPattern      = regexp.MustCompile(`^acc = acc \+ (-?\d+)(?: if acc ([<>]) (-?\d+))?$`)
	subtractInstructionPattern = regexp.MustCompile(`^acc = (-?\d+) - acc(?: if acc ([<>]) (-?\d+))?$`)
)

// accumulatorInstruction is either acc = acc + operand or acc = operand - acc,
// optionally only run when acc is less/greater than a threshold.
type accumulatorInstruction struct {
	operand     int
	subtractAcc bool // acc = operand - acc, instead of acc = acc + operand
	condition   byte // '<', '>', or 0 for unconditional
	threshold   int
}

func (i accumulatorInstruction) run(acc int) int {
	switch i.condition {
	case '<':
		if !(acc < i.threshold) {
			return acc
		}
	case '>':
		if !(acc > i.threshold) {
			return acc
		}
	}

	if i.subtractAcc {
		return i.operand - acc
	}

	return acc + i.operand
}

func parseAccumulatorInstruction(line string) (accumulatorInstruction, error) {
	var instruction accumulatorInstruction

	var match []string

	if match = addInstructionPattern.FindStringSubmatch(line); match == nil {
		if match = subtractInstructionPattern.FindStringSubmatch(line); match == nil {
			return instruction, fmt.Errorf("unrecognized instruction %q", line)
		}

		instruction.subtractAcc = true
	}

	instruction.operand, _ = strconv.Atoi(match[1])

	if match[2] != "" {
		instruction.condition = match[2][0]
		instruction.threshold, _ = strconv.Atoi(match[3])
	}

	return instruction, nil
}

func parseAccumulatorInstructions(r io.Reader) ([]accumulatorInstruction, error) {
	var instructions []accumulatorInstruction

	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		instruction, err := parseAccumulatorInstruction(line)
		if err != nil {
			return nil, err
		}

		instructions = append(instructions, instruction)
	}

	return instructions, scanner.Err()
}

// LocateItem runs the logistics software with the accumulator starting at the
// item number, and returns the location ID left in the accumulator.
func LocateItem(r io.Reader, item int) (int, error) {
	instructions, err := parseAccumulatorInstructions(r)
	if err != nil {
		return 0, err
	}

	acc := item

	for _, instruction := range instructions {
		acc = instruction.run(acc)
	}

	return acc, nil
}

// whenRun is the range of accumulator values the instruction actually runs on.
func (i accumulatorInstruction) whenRun() intervals.Range {
	switch i.condition {
	case '<':
		return intervals.Range{Start: math.MinInt64, End: int64(i.threshold) - 1}
	case '>':
		return intervals.Range{Start: int64(i.threshold) + 1, End: math.MaxInt64}
	}

	return intervals.Range{Start: math.MinInt64, End: math.MaxInt64}
}

// before is every accumulator value that ends up in the given values once this
// instruction has been run. Both operations can be undone, so the values that
// run it are the undone targets that meet its condition, and the values that
// skip it are the targets that don't.
func (i accumulatorInstruction) before(after intervals.RangeGroup) intervals.RangeGroup {
	undone := make(intervals.RangeGroup, len(after))

	for n, r := range after {
		if i.subtractAcc {
			// acc = operand - acc, so acc = operand - result (which flips the range)
			undone[n] = intervals.Range{Start: int64(i.operand) - r.End, End: int64(i.operand) - r.Start}
		} else {
			undone[n] = intervals.Range{Start: r.Start - int64(i.operand), End: r.End - int64(i.operand)}
		}
	}

	ran := i.whenRun()

	return append(undone.Within(ran), after.Without(ran)...).Normalized()
}

// CountLocationsForItem counts the starting accumulator values (location IDs,
// of any size or sign) that the program turns into the given item number, by
// working backwards from the item number through the instructions.
func CountLocationsForItem(r io.Reader, item int) (int, error) {
	instructions, err := parseAccumulatorInstructions(r)
	if err != nil {
		return 0, err
	}

	locations := intervals.RangeGroup{{Start: int64(item), End: int64(item)}}

	for n := len(instructions) - 1; n >= 0; n-- {
		locations = instructions[n].before(locations)
	}

	return locations.Size(), nil
}
