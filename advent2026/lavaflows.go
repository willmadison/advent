package advent2026

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/willmadison/advent/internal/location"
)

var (
	absoluteLocationPattern = regexp.MustCompile(`^([A-Z]+) is at (-?\d+),(-?\d+)$`)
	relativeLocationPattern = regexp.MustCompile(`^([A-Z]+) is ([+-]?\d+),([+-]?\d+) from ([A-Z]+)$`)
	betweenLocationPattern  = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)
)

// locationInstruction describes how to work out one named location: at fixed
// coordinates, offset from another location, or halfway between two others.
type locationInstruction struct {
	fixed    *location.Point
	offset   location.Point
	relative string
	between  [2]string
}

type namedLocationInstruction struct {
	name string
	locationInstruction
}

// parseLocationInstructions keys instructions by location name (the last
// instruction for a name wins).
func parseLocationInstructions(r io.Reader) (map[string]locationInstruction, error) {
	list, err := parseLocationInstructionList(r)
	if err != nil {
		return nil, err
	}

	instructions := map[string]locationInstruction{}

	for _, named := range list {
		instructions[named.name] = named.locationInstruction
	}

	return instructions, nil
}

// parseLocationInstructionList keeps every instruction, in order, since a
// location can be described by several of them.
func parseLocationInstructionList(r io.Reader) ([]namedLocationInstruction, error) {
	var instructions []namedLocationInstruction

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if m := absoluteLocationPattern.FindStringSubmatch(line); m != nil {
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])

			instructions = append(instructions, namedLocationInstruction{m[1], locationInstruction{fixed: &location.Point{X: x, Y: y}}})
		} else if m := relativeLocationPattern.FindStringSubmatch(line); m != nil {
			dx, _ := strconv.Atoi(m[2])
			dy, _ := strconv.Atoi(m[3])

			instructions = append(instructions, namedLocationInstruction{m[1], locationInstruction{offset: location.Point{X: dx, Y: dy}, relative: m[4]}})
		} else if m := betweenLocationPattern.FindStringSubmatch(line); m != nil {
			instructions = append(instructions, namedLocationInstruction{m[1], locationInstruction{between: [2]string{m[2], m[3]}}})
		} else {
			return nil, fmt.Errorf("unrecognized instruction %q", line)
		}
	}

	return instructions, scanner.Err()
}

// FindLocation follows the instructions as necessary to work out where the
// named location is. Unrelated instructions are never evaluated.
func FindLocation(r io.Reader, name string) (location.Point, error) {
	instructions, err := parseLocationInstructions(r)
	if err != nil {
		return location.Point{}, err
	}

	resolved := map[string]location.Point{}
	resolving := map[string]bool{}

	var resolve func(name string) (location.Point, error)

	resolve = func(name string) (location.Point, error) {
		if point, known := resolved[name]; known {
			return point, nil
		}

		instruction, described := instructions[name]
		if !described {
			return location.Point{}, fmt.Errorf("no instructions for location %s", name)
		}

		if resolving[name] {
			return location.Point{}, fmt.Errorf("location %s depends on itself", name)
		}

		resolving[name] = true
		defer delete(resolving, name)

		var point location.Point

		switch {
		case instruction.fixed != nil:
			point = *instruction.fixed
		case instruction.relative != "":
			from, err := resolve(instruction.relative)
			if err != nil {
				return location.Point{}, err
			}

			point = from.Add(instruction.offset)
		default:
			a, err := resolve(instruction.between[0])
			if err != nil {
				return location.Point{}, err
			}

			b, err := resolve(instruction.between[1])
			if err != nil {
				return location.Point{}, err
			}

			if (a.X+b.X)%2 != 0 || (a.Y+b.Y)%2 != 0 {
				return location.Point{}, fmt.Errorf("%s has no whole-number midpoint between %v and %v", name, a, b)
			}

			point = location.Point{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
		}

		resolved[name] = point

		return point, nil
	}

	return resolve(name)
}

// affine is constant + sum(coefficient * unknown), over exact rationals.
type affine struct {
	constant *big.Rat
	terms    map[string]*big.Rat
}

func newAffine() affine {
	return affine{constant: new(big.Rat), terms: map[string]*big.Rat{}}
}

func unknown(name string) affine {
	a := newAffine()
	a.terms[name] = big.NewRat(1, 1)

	return a
}

// addScaled adds k*other into a, dropping any term that cancels to zero.
func (a affine) addScaled(k *big.Rat, other affine) {
	a.constant.Add(a.constant, new(big.Rat).Mul(k, other.constant))

	for name, coefficient := range other.terms {
		sum := new(big.Rat).Mul(k, coefficient)

		if existing, present := a.terms[name]; present {
			sum.Add(sum, existing)
		}

		if sum.Sign() == 0 {
			delete(a.terms, name)
		} else {
			a.terms[name] = sum
		}
	}
}

// axisSolver incrementally solves a system of linear equations over the
// locations' coordinates along one axis (Gaussian elimination, one equation
// at a time).
type axisSolver struct {
	solved map[string]affine
}

// reduce rewrites a location as an expression over still-unsolved locations.
func (s *axisSolver) reduce(name string) affine {
	solved, present := s.solved[name]
	if !present {
		return unknown(name)
	}

	reduced := newAffine()
	reduced.constant.Set(solved.constant)

	for other, coefficient := range solved.terms {
		reduced.addScaled(coefficient, s.reduce(other))
	}

	s.solved[name] = reduced

	return reduced
}

// constrain adds the equation sum(coefficients[name] * name) = rhs. It reports
// false if the equation contradicts the ones before it.
func (s *axisSolver) constrain(coefficients map[string]int64, rhs int64) bool {
	equation := newAffine()
	equation.constant.SetInt64(-rhs)

	for name, coefficient := range coefficients {
		equation.addScaled(big.NewRat(coefficient, 1), s.reduce(name))
	}

	// equation now reads: constant + sum(terms) = 0
	for pivot, pivotCoefficient := range equation.terms {
		solution := newAffine()
		solution.constant.Neg(equation.constant)
		solution.constant.Quo(solution.constant, pivotCoefficient)

		for name, coefficient := range equation.terms {
			if name == pivot {
				continue
			}

			solution.terms[name] = new(big.Rat).Neg(new(big.Rat).Quo(coefficient, pivotCoefficient))
		}

		s.solved[pivot] = solution

		return true
	}

	return equation.constant.Sign() == 0
}

// SolveLocation treats the instructions as a system of linear equations (every
// instruction constrains its locations in both directions, e.g. knowing the
// midpoint and one end gives the other end) and solves it exactly. It returns
// an error unless the named location is fully determined at whole-number
// coordinates.
func SolveLocation(r io.Reader, name string) (location.Point, error) {
	instructions, err := parseLocationInstructionList(r)
	if err != nil {
		return location.Point{}, err
	}

	var coordinates [2]int

	for axis := range coordinates {
		solver := &axisSolver{solved: map[string]affine{}}

		for _, named := range instructions {
			var (
				coefficients map[string]int64
				rhs          int64
			)

			switch {
			case named.fixed != nil:
				coefficients = map[string]int64{named.name: 1}
				rhs = int64(axisOf(*named.fixed, axis))
			case named.relative != "":
				coefficients = map[string]int64{named.name: 1}
				coefficients[named.relative]--
				rhs = int64(axisOf(named.offset, axis))
			default:
				coefficients = map[string]int64{named.name: 2}
				coefficients[named.between[0]]--
				coefficients[named.between[1]]--
			}

			if !solver.constrain(coefficients, rhs) {
				return location.Point{}, fmt.Errorf("instruction for %s contradicts the others", named.name)
			}
		}

		value := solver.reduce(name)

		if len(value.terms) > 0 {
			return location.Point{}, fmt.Errorf("instructions don't pin down %s", name)
		}

		if !value.constant.IsInt() {
			return location.Point{}, fmt.Errorf("%s is not at whole-number coordinates", name)
		}

		coordinates[axis] = int(value.constant.Num().Int64())
	}

	return location.Point{X: coordinates[0], Y: coordinates[1]}, nil
}

func axisOf(p location.Point, axis int) int {
	if axis == 0 {
		return p.X
	}

	return p.Y
}
