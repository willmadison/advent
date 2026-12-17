package advent2026

import (
	"container/heap"
	"fmt"
	"io"
	"math"
	"regexp"
	"strings"

	"github.com/willmadison/advent/internal/containers"
	"github.com/willmadison/advent/internal/location"
)

const workshopRootRoom = 'T'

var workshopRoomHeader = regexp.MustCompile(`^Room "(.)":$`)

// workshopRoom is one room type: the grid of room names it expands to in
// recursive mode, and the walls and floors it has in mundane mode.
type workshopRoom struct {
	recursive [][]byte
	mundane   [][]byte
}

func parseWorkshopRooms(r io.Reader) (map[byte]workshopRoom, int, error) {
	input, err := io.ReadAll(r)
	if err != nil {
		return nil, 0, err
	}

	rooms := map[byte]workshopRoom{}

	var (
		name   byte
		blocks [][][]byte
		block  [][]byte
		size   int
	)

	finishRoom := func() error {
		if block != nil {
			blocks = append(blocks, block)
			block = nil
		}

		if name == 0 {
			return nil
		}

		if len(blocks) != 2 {
			return fmt.Errorf("room %q should have a recursive and a mundane diagram, found %d diagrams", name, len(blocks))
		}

		for _, diagram := range blocks {
			if size == 0 {
				size = len(diagram)
			}

			if len(diagram) != size {
				return fmt.Errorf("room %q has a %d row diagram, expected %d", name, len(diagram), size)
			}

			for _, row := range diagram {
				if len(row) != size {
					return fmt.Errorf("room %q has a row of %d tiles, expected %d", name, len(row), size)
				}
			}
		}

		rooms[name] = workshopRoom{recursive: blocks[0], mundane: blocks[1]}
		name, blocks = 0, nil

		return nil
	}

	for _, line := range strings.Split(string(input), "\n") {
		line = strings.TrimSpace(line)

		switch header := workshopRoomHeader.FindStringSubmatch(line); {
		case header != nil:
			if err := finishRoom(); err != nil {
				return nil, 0, err
			}

			name = header[1][0]
		case line == "":
			if block != nil {
				blocks = append(blocks, block)
				block = nil
			}
		default:
			block = append(block, []byte(line))
		}
	}

	if err := finishRoom(); err != nil {
		return nil, 0, err
	}

	for roomName, room := range rooms {
		for _, row := range room.recursive {
			for _, name := range row {
				if _, known := rooms[name]; !known {
					return nil, 0, fmt.Errorf("room %q refers to unknown room %q", roomName, name)
				}
			}
		}
	}

	return rooms, size, nil
}

// A port is a doorway on one side of a block of rooms; index is how far along
// that side it is, counted in tiles.
type port struct {
	side  int
	index int
}

// portDistances maps each port that can reach some other port of the same
// block (a live port) to the fewest steps to each of those others.
type portDistances map[port]map[port]int

// Sides, in the order the directions table lists them.
const (
	sideTop = iota
	sideBottom
	sideLeft
	sideRight
)

var (
	// sideStep is the (row, column) step that leaves a block through a side.
	sideStep = map[int]location.Coordinate{
		sideTop:    {Row: -1},
		sideBottom: {Row: 1},
		sideLeft:   {Col: -1},
		sideRight:  {Col: 1},
	}

	oppositeSide = map[int]int{sideTop: sideBottom, sideBottom: sideTop, sideLeft: sideRight, sideRight: sideLeft}
)

// mundanePortDistances is the walking distance between every pair of doorways
// of one room, found by a breadth first search through its open floor.
func mundanePortDistances(room workshopRoom, size int) portDistances {
	doors := map[port]location.Coordinate{}

	for i := 0; i < size; i++ {
		if room.mundane[0][i] == '.' {
			doors[port{sideTop, i}] = location.Coordinate{Row: 0, Col: i}
		}

		if room.mundane[size-1][i] == '.' {
			doors[port{sideBottom, i}] = location.Coordinate{Row: size - 1, Col: i}
		}

		if room.mundane[i][0] == '.' {
			doors[port{sideLeft, i}] = location.Coordinate{Row: i, Col: 0}
		}

		if room.mundane[i][size-1] == '.' {
			doors[port{sideRight, i}] = location.Coordinate{Row: i, Col: size - 1}
		}
	}

	distances := portDistances{}

	for from, start := range doors {
		reached := map[location.Coordinate]int{start: 0}

		queue := containers.NewQueue[location.Coordinate]()
		queue.Enqueue(start)

		for queue.Size() > 0 {
			tile, _ := queue.Dequeue()

			for _, direction := range directions {
				next := location.Coordinate{Row: tile.Row + direction.step.Row, Col: tile.Col + direction.step.Col}

				if !next.InBounds(size, size) || room.mundane[next.Row][next.Col] != '.' {
					continue
				}

				if _, seen := reached[next]; !seen {
					reached[next] = reached[tile] + 1
					queue.Enqueue(next)
				}
			}
		}

		for to, door := range doors {
			if steps, reachable := reached[door]; to != from && reachable {
				if distances[from] == nil {
					distances[from] = map[port]int{}
				}

				distances[from][to] = steps
			}
		}
	}

	return distances
}

// A blockNode is one of a sub-block's ports, inside a grid of sub-blocks.
type blockNode struct {
	row, col int
	port     port
}

type blockSearchItem struct {
	node     blockNode
	distance int
}

type blockSearchQueue []blockSearchItem

func (q blockSearchQueue) Len() int           { return len(q) }
func (q blockSearchQueue) Less(i, j int) bool { return q[i].distance < q[j].distance }
func (q blockSearchQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *blockSearchQueue) Push(x any)        { *q = append(*q, x.(blockSearchItem)) }
func (q *blockSearchQueue) Pop() any {
	old := *q
	item := old[len(old)-1]
	*q = old[:len(old)-1]

	return item
}

// expandPortDistances works out each room type's port distances one recursive
// level up. A block of the new level is a size x size grid of blocks of the
// previous level (each width tiles wide, with the summary previous), joined
// door to door, so the new distances come from a shortest path search over
// that grid in which a sub-block is just its live ports and the distances
// between them. A port that can't reach any other port of its block can't be
// passed through, so only live ports matter.
func expandPortDistances(rooms map[byte]workshopRoom, size int, previous map[byte]portDistances, width int) map[byte]portDistances {
	expanded := map[byte]portDistances{}

	for name, room := range rooms {
		grid := room.recursive

		// the port of the whole block that a sub-block's outward facing port is
		outer := func(node blockNode) (port, bool) {
			switch {
			case node.port.side == sideTop && node.row == 0:
				return port{sideTop, node.col*width + node.port.index}, true
			case node.port.side == sideBottom && node.row == size-1:
				return port{sideBottom, node.col*width + node.port.index}, true
			case node.port.side == sideLeft && node.col == 0:
				return port{sideLeft, node.row*width + node.port.index}, true
			case node.port.side == sideRight && node.col == size-1:
				return port{sideRight, node.row*width + node.port.index}, true
			}

			return port{}, false
		}

		search := func(start blockNode) map[blockNode]int {
			distances := map[blockNode]int{start: 0}

			queue := &blockSearchQueue{{node: start}}

			for queue.Len() > 0 {
				item := heap.Pop(queue).(blockSearchItem)

				if distances[item.node] < item.distance {
					continue
				}

				visit := func(next blockNode, steps int) {
					if known, seen := distances[next]; !seen || item.distance+steps < known {
						distances[next] = item.distance + steps
						heap.Push(queue, blockSearchItem{node: next, distance: item.distance + steps})
					}
				}

				// through the sub-block
				for other, steps := range previous[grid[item.node.row][item.node.col]][item.node.port] {
					visit(blockNode{item.node.row, item.node.col, other}, steps)
				}

				// out of the sub-block into its neighbor, one step
				step := sideStep[item.node.port.side]
				neighbor := location.Coordinate{Row: item.node.row + step.Row, Col: item.node.col + step.Col}

				if neighbor.InBounds(size, size) {
					arriving := port{oppositeSide[item.node.port.side], item.node.port.index}

					if _, live := previous[grid[neighbor.Row][neighbor.Col]][arriving]; live {
						visit(blockNode{neighbor.Row, neighbor.Col, arriving}, 1)
					}
				}
			}

			return distances
		}

		summary := portDistances{}

		for row := 0; row < size; row++ {
			for col := 0; col < size; col++ {
				for subPort := range previous[grid[row][col]] {
					start := blockNode{row, col, subPort}

					startPort, onOuterEdge := outer(start)
					if !onOuterEdge {
						continue
					}

					for node, steps := range search(start) {
						if endPort, reachedOuterEdge := outer(node); reachedOuterEdge && node != start {
							if summary[startPort] == nil {
								summary[startPort] = map[port]int{}
							}

							summary[startPort][endPort] = steps
						}
					}
				}
			}
		}

		expanded[name] = summary
	}

	return expanded
}

// ShortestWorkshopCrossing starts with a recursive deployment of room T,
// performs the given number of recursive expansions, deploys every room in
// mundane mode, and finds the fewest steps from the left edge of the resulting
// map to its right edge.
//
// The full map is far too large to build, but every block of rooms behaves like
// a single room: only a handful of its doorways connect to anything else. So it
// keeps just those doorways and the distances between them, and builds each
// level of the recursion from the one before.
func ShortestWorkshopCrossing(r io.Reader, expansions int) (int, error) {
	rooms, size, err := parseWorkshopRooms(r)
	if err != nil {
		return 0, err
	}

	if _, hasRoot := rooms[workshopRootRoom]; !hasRoot {
		return 0, fmt.Errorf("no room %q", workshopRootRoom)
	}

	summaries := map[byte]portDistances{}
	for name, room := range rooms {
		summaries[name] = mundanePortDistances(room, size)
	}

	// summaries now describe single mundane rooms (width 1); each pass gives
	// blocks that are size times wider, ending with the map after `expansions`
	// recursive expansions of the root room
	width := 1

	for level := 0; level <= expansions; level++ {
		summaries = expandPortDistances(rooms, size, summaries, width)
		width *= size
	}

	fewest := math.MaxInt

	for from, others := range summaries[workshopRootRoom] {
		for to, steps := range others {
			if from.side == sideLeft && to.side == sideRight {
				fewest = min(fewest, steps)
			}
		}
	}

	if fewest == math.MaxInt {
		return 0, fmt.Errorf("there is no way across the workshop")
	}

	return fewest, nil
}
