package advent2026

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"slices"
	"strings"

	"github.com/willmadison/advent/internal/location"
)

// Each trace is the set of directions it connects, one bit per direction.
const (
	connectsUp = 1 << iota
	connectsRight
	connectsDown
	connectsLeft
)

type traceShape struct {
	symbol    byte
	mask      uint8
	printTime int
}

var traceShapes = []traceShape{
	{'|', connectsUp | connectsDown, 2},
	{'-', connectsLeft | connectsRight, 3},
	{'F', connectsDown | connectsRight, 5},
	{'7', connectsDown | connectsLeft, 7},
	{'L', connectsUp | connectsRight, 11},
	{'J', connectsUp | connectsLeft, 13},
}

// directions pairs each connection bit with the coordinate step it points
// along and the bit the neighbor must have to connect back.
var directions = []struct {
	bit, opposite uint8
	step          location.Coordinate
}{
	{connectsUp, connectsDown, location.Coordinate{Row: -1}},
	{connectsRight, connectsLeft, location.Coordinate{Col: 1}},
	{connectsDown, connectsUp, location.Coordinate{Row: 1}},
	{connectsLeft, connectsRight, location.Coordinate{Col: -1}},
}

// possibleMasks is a bitset: bit m is set when a tile may connect in exactly
// the directions of mask m. An obstruction (and anything off the board)
// connects nowhere, which is mask 0.
type possibleMasks uint16

const noConnections possibleMasks = 1 << 0

func (p possibleMasks) has(mask uint8) bool { return p&(1<<mask) != 0 }

func masksOf(shapes ...traceShape) possibleMasks {
	var masks possibleMasks

	for _, shape := range shapes {
		masks |= 1 << shape.mask
	}

	return masks
}

// traceBoard holds every tile's remaining possible shapes, row by row.
type traceBoard struct {
	rows, cols int
	tiles      []possibleMasks
}

func (b *traceBoard) index(c location.Coordinate) int { return c.Row*b.cols + c.Col }

func (b *traceBoard) coordinate(index int) location.Coordinate {
	return location.Coordinate{Row: index / b.cols, Col: index % b.cols}
}

// possible is what a tile may be; anything off the board connects nowhere.
func (b *traceBoard) possible(c location.Coordinate) possibleMasks {
	if !c.InBounds(b.rows, b.cols) {
		return noConnections
	}

	return b.tiles[b.index(c)]
}

func (b *traceBoard) clone() *traceBoard {
	return &traceBoard{rows: b.rows, cols: b.cols, tiles: slices.Clone(b.tiles)}
}

func (p possibleMasks) count() int { return bits.OnesCount16(uint16(p)) }

func (p possibleMasks) only() uint8 { return uint8(bits.TrailingZeros16(uint16(p))) }

func parseTraceBoard(r io.Reader) (*traceBoard, error) {
	board := &traceBoard{}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if board.cols == 0 {
			board.cols = len(line)
		} else if len(line) != board.cols {
			return nil, fmt.Errorf("row %d is %d tiles wide, expected %d", board.rows+1, len(line), board.cols)
		}

		for col := range line {
			switch symbol := line[col]; symbol {
			case '#':
				board.tiles = append(board.tiles, noConnections)
			case '.':
				board.tiles = append(board.tiles, masksOf(traceShapes...))
			default:
				shape, known := shapeForSymbol(symbol)
				if !known {
					return nil, fmt.Errorf("unknown tile %q", symbol)
				}

				board.tiles = append(board.tiles, masksOf(shape))
			}
		}

		board.rows++
	}

	return board, scanner.Err()
}

func shapeForSymbol(symbol byte) (traceShape, bool) {
	for _, shape := range traceShapes {
		if shape.symbol == symbol {
			return shape, true
		}
	}

	return traceShape{}, false
}

// narrow removes the shapes a tile can no longer be: a shape stays possible
// only if, in every direction, the neighbor there could agree about whether the
// two tiles connect.
func (b *traceBoard) narrow(tile location.Coordinate) possibleMasks {
	current := b.tiles[b.index(tile)]
	narrowed := current

	for mask := uint8(0); mask < 16; mask++ {
		if !current.has(mask) {
			continue
		}

		for _, direction := range directions {
			neighbor := b.possible(location.Coordinate{Row: tile.Row + direction.step.Row, Col: tile.Col + direction.step.Col})

			agrees := false

			for neighborMask := uint8(0); neighborMask < 16; neighborMask++ {
				if neighbor.has(neighborMask) && (mask&direction.bit != 0) == (neighborMask&direction.opposite != 0) {
					agrees = true
					break
				}
			}

			if !agrees {
				narrowed &^= 1 << mask
				break
			}
		}
	}

	return narrowed
}

// propagate narrows the dirty tiles, and whichever neighbors of a changed tile
// that unlocks, until nothing changes. It reports false on a contradiction.
func (b *traceBoard) propagate(dirty []int) bool {
	queued := make([]bool, len(b.tiles))

	for _, index := range dirty {
		queued[index] = true
	}

	for len(dirty) > 0 {
		index := dirty[len(dirty)-1]
		dirty = dirty[:len(dirty)-1]
		queued[index] = false

		tile := b.coordinate(index)
		narrowed := b.narrow(tile)

		if narrowed == 0 {
			return false
		}

		if narrowed == b.tiles[index] {
			continue
		}

		b.tiles[index] = narrowed

		for _, direction := range directions {
			neighbor := location.Coordinate{Row: tile.Row + direction.step.Row, Col: tile.Col + direction.step.Col}

			if neighbor.InBounds(b.rows, b.cols) && !queued[b.index(neighbor)] {
				queued[b.index(neighbor)] = true
				dirty = append(dirty, b.index(neighbor))
			}
		}
	}

	return true
}

// around is the tile at index along with its neighbors on the board: whatever
// has to be re-examined after that tile is changed from outside.
func (b *traceBoard) around(index int) []int {
	tile := b.coordinate(index)
	affected := []int{index}

	for _, direction := range directions {
		neighbor := location.Coordinate{Row: tile.Row + direction.step.Row, Col: tile.Col + direction.step.Col}

		if neighbor.InBounds(b.rows, b.cols) {
			affected = append(affected, b.index(neighbor))
		}
	}

	return affected
}

// restrict limits a tile to the given shapes and propagates the consequences.
// It reports false on a contradiction.
func (b *traceBoard) restrict(index int, allowed possibleMasks) bool {
	b.tiles[index] &= allowed

	if b.tiles[index] == 0 {
		return false
	}

	return b.propagate(b.around(index))
}

func (b *traceBoard) propagateAll() bool {
	all := make([]int, len(b.tiles))
	for i := range all {
		all[i] = i
	}

	return b.propagate(all)
}

// loopStatus walks the tiles whose shapes are settled, following the
// connections between them. It reports the size of the largest closed loop of
// settled tiles and how many closed loops there are.
func (b *traceBoard) closedLoops() (sizes []int) {
	visited := make([]bool, len(b.tiles))

	settled := func(c location.Coordinate) bool {
		return c.InBounds(b.rows, b.cols) && b.tiles[b.index(c)].count() == 1 && b.tiles[b.index(c)] != noConnections
	}

	for start := range b.tiles {
		if visited[start] || !settled(b.coordinate(start)) {
			continue
		}

		closed := true
		size := 0
		stack := []int{start}
		visited[start] = true

		for len(stack) > 0 {
			index := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			size++

			tile := b.coordinate(index)
			mask := b.tiles[index].only()

			for _, direction := range directions {
				if mask&direction.bit == 0 {
					continue
				}

				neighbor := location.Coordinate{Row: tile.Row + direction.step.Row, Col: tile.Col + direction.step.Col}

				if !settled(neighbor) {
					closed = false
					continue
				}

				if !visited[b.index(neighbor)] {
					visited[b.index(neighbor)] = true
					stack = append(stack, b.index(neighbor))
				}
			}
		}

		if closed {
			sizes = append(sizes, size)
		}
	}

	return sizes
}

func (b *traceBoard) numTraces() int {
	var count int

	for _, tile := range b.tiles {
		if tile != noConnections {
			count++
		}
	}

	return count
}

// hasPrematureLoop reports whether the settled tiles already close a loop that
// doesn't take in every trace; such a loop can never be joined to the rest.
func (b *traceBoard) hasPrematureLoop(traces int) bool {
	for _, size := range b.closedLoops() {
		if size != traces {
			return true
		}
	}

	return false
}

// probe tentatively settles each undecided tile each way it could go. A way
// that contradicts the other traces, or closes off a loop too small to take in
// every trace, is ruled out for good. It repeats until nothing more is ruled
// out, and reports false if that leaves some tile with no way to go.
func (b *traceBoard) probe(traces int) bool {
	for changed := true; changed; {
		changed = false

		for index := range b.tiles {
			for mask := uint8(0); mask < 16 && b.tiles[index].count() > 1; mask++ {
				if !b.tiles[index].has(mask) {
					continue
				}

				trial := b.clone()

				if trial.restrict(index, 1<<mask) && !trial.hasPrematureLoop(traces) {
					continue
				}

				changed = true

				if !b.restrict(index, ^(possibleMasks(1) << mask)) {
					return false
				}
			}
		}
	}

	return true
}

// completeLoops finds every way to settle all the remaining tiles so that all
// the traces form one closed loop, giving up after limit solutions.
func (b *traceBoard) completeLoops(limit int) []*traceBoard {
	var solutions []*traceBoard

	traces := b.numTraces()

	if !b.probe(traces) {
		return nil
	}

	var search func(board *traceBoard, near int)

	search = func(board *traceBoard, near int) {
		if len(solutions) >= limit {
			return
		}

		// a closed loop that doesn't take in every trace can never be joined up
		for _, size := range board.closedLoops() {
			if size != traces {
				return
			}
		}

		// branch on an undecided tile, preferring two-way choices close to the
		// last one so that dead ends show up quickly
		choice, fewest := -1, 7

		for offset := range board.tiles {
			index := (near + offset) % len(board.tiles)
			count := board.tiles[index].count()

			if count > 1 && count < fewest {
				choice, fewest = index, count

				if count == 2 {
					break
				}
			}
		}

		if choice < 0 {
			if loops := board.closedLoops(); len(loops) == 1 && loops[0] == traces {
				solutions = append(solutions, board)
			}

			return
		}

		for mask := uint8(0); mask < 16; mask++ {
			if !board.tiles[choice].has(mask) {
				continue
			}

			next := board.clone()

			if next.restrict(choice, 1<<mask) {
				search(next, choice)
			}
		}
	}

	search(b, 0)

	return solutions
}

func (b *traceBoard) rowsAsText() []string {
	rows := make([]string, b.rows)

	for row := range rows {
		line := make([]byte, b.cols)

		for col := range line {
			line[col] = symbolFor(b.tiles[row*b.cols+col])
		}

		rows[row] = string(line)
	}

	return rows
}

// symbolFor is the single shape a tile must be, '#' for an obstruction, or '.'
// when more than one shape is still possible.
func symbolFor(masks possibleMasks) byte {
	if masks == noConnections {
		return '#'
	}

	for _, shape := range traceShapes {
		if masks == masksOf(shape) {
			return shape.symbol
		}
	}

	return '.'
}

// DeduceTraces returns the board with every damaged trace whose shape is
// forced filled in; the rest stay '.'.
func DeduceTraces(r io.Reader) ([]string, error) {
	board, err := parseTraceBoard(r)
	if err != nil {
		return nil, err
	}

	if !board.propagateAll() {
		return nil, errors.New("the traces contradict each other")
	}

	return board.rowsAsText(), nil
}

// RepairTraces fills in every damaged trace so that all the traces form a
// single closed loop.
func RepairTraces(r io.Reader) ([]string, error) {
	board, err := parseTraceBoard(r)
	if err != nil {
		return nil, err
	}

	if !board.propagateAll() {
		return nil, errors.New("the traces contradict each other")
	}

	solutions := board.completeLoops(2)

	switch len(solutions) {
	case 0:
		return nil, errors.New("no way to join the traces into a single loop")
	case 1:
		return solutions[0].rowsAsText(), nil
	default:
		return nil, errors.New("more than one way to join the traces into a single loop")
	}
}

func printTime(rows []string) int {
	var total int

	for row, line := range rows {
		for col := range line {
			shape, isTrace := shapeForSymbol(line[col])
			if !isTrace {
				continue
			}

			total += shape.printTime * (1 + row + 1000*col)
		}
	}

	return total
}

func PrintTime(r io.Reader) (int, error) {
	rows, err := DeduceTraces(r)
	if err != nil {
		return 0, err
	}

	if len(rows) == 0 {
		return 0, errors.New("empty mainboard")
	}

	return printTime(rows), nil
}

func PrintTimeOfRepairedBoard(r io.Reader) (int, error) {
	rows, err := RepairTraces(r)
	if err != nil {
		return 0, err
	}

	return printTime(rows), nil
}
