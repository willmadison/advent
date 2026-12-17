package main

import (
	"fmt"
	"io"

	"github.com/willmadison/advent/advent2026"
	"github.com/willmadison/advent/internal/location"
)

// Solver solves one part of a puzzle from its input, returning the answer to
// submit. Anything printable works as an answer, which is why it is an any.
type Solver func(io.Reader) (any, error)

// solvers maps a puzzle day (DAY env var, e.g. "1") to its solver for the
// current year. Part 2 uses the key "<day>.2" (run with PART=2). Add one line
// per day as you solve it, e.g.:
//
//	"1": func(r io.Reader) (any, error) { return advent2026.CountThings(r) },
var solvers = map[string]Solver{
	"1":   func(r io.Reader) (any, error) { return advent2026.ProductOfThreeMostCommonIDs(r) },
	"1.2": func(r io.Reader) (any, error) { return advent2026.ProductOfThreeLeastCommonIDs(r) },
	"2":   func(r io.Reader) (any, error) { return advent2026.WaypointDistance(r) },
	"2.2": func(r io.Reader) (any, error) { return advent2026.MaxWaypointDistance(r) },
	"3":   func(r io.Reader) (any, error) { return advent2026.CountTreeSquares(r) },
	"3.2": func(r io.Reader) (any, error) { return advent2026.CountRotatedTreeSquares(r) },
	"4":   func(r io.Reader) (any, error) { return advent2026.TotalBarcodePrinterInstructions(r) },
	"4.2": func(r io.Reader) (any, error) { return advent2026.MinInstructionsForGiantBarcode(r) },
	"5":   func(r io.Reader) (any, error) { return advent2026.SumReachableMicrowaveValues(r) },
	"5.2": func(r io.Reader) (any, error) { return advent2026.SumAllReachableMicrowaveValues(r) },
	"6":   func(r io.Reader) (any, error) { return advent2026.FindMiddleLight(r) },
	"6.2": func(r io.Reader) (any, error) {
		anchors := map[int]location.Point{
			1: {X: 47, Y: 30},
			2: {X: 29, Y: 59},
			3: {X: 56, Y: 35},
		}

		light, err := advent2026.LocateLight(r, anchors, 2026)
		if err != nil {
			return nil, err
		}

		return fmt.Sprintf("%d,%d", light.X, light.Y), nil
	},
	"7": func(r io.Reader) (any, error) {
		shovel, err := advent2026.FindLocation(r, "SHOVEL")
		if err != nil {
			return nil, err
		}

		return fmt.Sprintf("%d,%d", shovel.X, shovel.Y), nil
	},
	"7.2": func(r io.Reader) (any, error) {
		x, err := advent2026.SolveLocation(r, "X")
		if err != nil {
			return nil, err
		}

		return fmt.Sprintf("%d,%d", x.X, x.Y), nil
	},
	"8":    func(r io.Reader) (any, error) { return advent2026.GeneratePassword(r) },
	"8.2":  func(r io.Reader) (any, error) { return advent2026.GeneratePasswordWithOffset(r) },
	"9":    func(r io.Reader) (any, error) { return advent2026.PrintTime(r) },
	"9.2":  func(r io.Reader) (any, error) { return advent2026.PrintTimeOfRepairedBoard(r) },
	"10":   func(r io.Reader) (any, error) { return advent2026.ProductOfMinRobotInstructions(r) },
	"10.2": func(r io.Reader) (any, error) { return advent2026.ProductOfMinBroadcastInstructions(r) },
	"11":   func(r io.Reader) (any, error) { return advent2026.LocateItem(r, 2026) },
	"11.2": func(r io.Reader) (any, error) { return advent2026.CountLocationsForItem(r, 2026) },
	"12":   func(r io.Reader) (any, error) { return advent2026.ShortestWorkshopCrossing(r, 8) },
}
