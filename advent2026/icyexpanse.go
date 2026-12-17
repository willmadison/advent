package advent2026

import (
	"bufio"
	"container/heap"
	"fmt"
	"io"
	"math"
	"math/bits"
	"slices"
	"strings"

	"github.com/willmadison/advent/internal/containers"
	"github.com/willmadison/advent/internal/location"
)

type robotRegion struct {
	rows, cols int
	walls      map[location.Coordinate]struct{}
	robots     []location.Coordinate
	shelters   []location.Coordinate
}

func parseRobotRegions(r io.Reader) ([]robotRegion, error) {
	var regions []robotRegion

	var current *robotRegion

	var row int

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 16*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			if current != nil {
				regions = append(regions, *current)
				current, row = nil, 0
			}

			continue
		}

		if current == nil {
			current = &robotRegion{walls: map[location.Coordinate]struct{}{}}
		}

		current.cols = max(current.cols, len(line))

		for col := range line {
			tile := location.Coordinate{Row: row, Col: col}

			switch line[col] {
			case '#':
				current.walls[tile] = struct{}{}
			case '@':
				current.robots = append(current.robots, tile)
			case 'S':
				current.shelters = append(current.shelters, tile)
			case '.':
			default:
				return nil, fmt.Errorf("unknown tile %q", line[col])
			}
		}

		row++
		current.rows = row
	}

	if current != nil {
		regions = append(regions, *current)
	}

	return regions, scanner.Err()
}

// distancesFrom is the fewest moves from start to every reachable tile.
func (g robotRegion) distancesFrom(start location.Coordinate) map[location.Coordinate]int {
	distances := map[location.Coordinate]int{start: 0}

	queue := containers.NewQueue[location.Coordinate]()
	queue.Enqueue(start)

	for queue.Size() > 0 {
		tile, _ := queue.Dequeue()

		for _, direction := range directions {
			next := location.Coordinate{Row: tile.Row + direction.step.Row, Col: tile.Col + direction.step.Col}

			if !next.InBounds(g.rows, g.cols) {
				continue
			}

			if _, wall := g.walls[next]; wall {
				continue
			}

			if _, seen := distances[next]; !seen {
				distances[next] = distances[tile] + 1
				queue.Enqueue(next)
			}
		}
	}

	return distances
}

// minInstructions is the cheapest way to send every robot to its own shelter:
// the best one-to-one pairing of robots with shelters, by walking distance.
func (g robotRegion) minInstructions() (int, error) {
	if len(g.robots) != len(g.shelters) {
		return 0, fmt.Errorf("%d robots but %d shelters", len(g.robots), len(g.shelters))
	}

	const unreachable = math.MaxInt / 4

	cost := make([][]int, len(g.robots))

	for i, robot := range g.robots {
		distances := g.distancesFrom(robot)
		cost[i] = make([]int, len(g.shelters))

		for j, shelter := range g.shelters {
			if distance, reachable := distances[shelter]; reachable {
				cost[i][j] = distance
			} else {
				cost[i][j] = unreachable
			}
		}
	}

	// best[taken] is the cheapest way to send the first popcount(taken) robots
	// to exactly the shelters in taken.
	best := make([]int, 1<<len(g.shelters))
	for taken := 1; taken < len(best); taken++ {
		best[taken] = unreachable
	}

	for taken := range best {
		robot := bits.OnesCount(uint(taken))

		if robot >= len(g.robots) || best[taken] >= unreachable {
			continue
		}

		for shelter := range g.shelters {
			if taken&(1<<shelter) != 0 || cost[robot][shelter] >= unreachable {
				continue
			}

			next := taken | 1<<shelter
			best[next] = min(best[next], best[taken]+cost[robot][shelter])
		}
	}

	total := best[len(best)-1]
	if total >= unreachable {
		return 0, fmt.Errorf("not every robot can reach a shelter")
	}

	return total, nil
}

func ProductOfMinRobotInstructions(r io.Reader) (int, error) {
	regions, err := parseRobotRegions(r)
	if err != nil {
		return 0, err
	}

	product := 1

	for i, region := range regions {
		instructions, err := region.minInstructions()
		if err != nil {
			return 0, fmt.Errorf("region %d: %w", i+1, err)
		}

		product *= instructions
	}

	return product, nil
}

// broadcastMinInstructions is the fewest instructions, each sent to every robot
// at once, that leave every robot standing on a shelter. A robot that can't
// make a move (a wall, the edge, or another robot that isn't moving out of the
// way) stays put. It runs A* over the robots' arrangement: one instruction
// moves a robot at most one tile, so the farthest any robot is from its
// nearest shelter never overestimates what's left.
func (g robotRegion) broadcastMinInstructions() (int, error) {
	if len(g.robots) != len(g.shelters) {
		return 0, fmt.Errorf("%d robots but %d shelters", len(g.robots), len(g.shelters))
	}

	tiles := g.rows * g.cols
	index := func(c location.Coordinate) int { return c.Row*g.cols + c.Col }

	open := make([]bool, tiles)
	for row := 0; row < g.rows; row++ {
		for col := 0; col < g.cols; col++ {
			_, wall := g.walls[location.Coordinate{Row: row, Col: col}]
			open[row*g.cols+col] = !wall
		}
	}

	// how far each tile is from its nearest shelter (multi-source BFS)
	const unreachable = math.MaxInt / 4

	toShelter := make([]int, tiles)
	for i := range toShelter {
		toShelter[i] = unreachable
	}

	isShelter := make([]bool, tiles)

	queue := containers.NewQueue[int]()

	for _, shelter := range g.shelters {
		toShelter[index(shelter)] = 0
		isShelter[index(shelter)] = true
		queue.Enqueue(index(shelter))
	}

	for queue.Size() > 0 {
		tile, _ := queue.Dequeue()
		row, col := tile/g.cols, tile%g.cols

		for _, direction := range directions {
			next := location.Coordinate{Row: row + direction.step.Row, Col: col + direction.step.Col}

			if !next.InBounds(g.rows, g.cols) || !open[index(next)] || toShelter[index(next)] != unreachable {
				continue
			}

			toShelter[index(next)] = toShelter[tile] + 1
			queue.Enqueue(index(next))
		}
	}

	heuristic := func(state []int) int {
		var farthest int

		for _, tile := range state {
			farthest = max(farthest, toShelter[tile])
		}

		return farthest
	}

	key := func(state []int) string {
		packed := make([]byte, 0, len(state)*3)

		for _, tile := range state {
			packed = append(packed, byte(tile), byte(tile>>8), byte(tile>>16))
		}

		return string(packed)
	}

	// moves one instruction. Robots nearer the direction of travel go first, so
	// a robot can step into the tile the robot ahead of it just left.
	move := func(state []int, direction int) []int {
		step := directions[direction].step
		next := slices.Clone(state)

		order := make([]int, len(next))
		for i := range order {
			order[i] = i
		}

		// state is sorted in reading order, which already has the front robots
		// first when travelling up or left, and last when travelling down or right
		if step.Row > 0 || step.Col > 0 {
			slices.Reverse(order)
		}

		for _, i := range order {
			row, col := next[i]/g.cols, next[i]%g.cols
			target := location.Coordinate{Row: row + step.Row, Col: col + step.Col}

			if !target.InBounds(g.rows, g.cols) || !open[index(target)] || slices.Contains(next, index(target)) {
				continue
			}

			next[i] = index(target)
		}

		slices.Sort(next)

		return next
	}

	start := make([]int, len(g.robots))
	for i, robot := range g.robots {
		start[i] = index(robot)
	}

	slices.Sort(start)

	if heuristic(start) >= unreachable {
		return 0, fmt.Errorf("not every robot can reach a shelter")
	}

	type search struct {
		state []int
		moves int
	}

	nodes := []search{{state: start}}
	fewestMoves := map[string]int{key(start): 0}

	// the heap holds priority<<32 | node, so it orders nodes by moves + heuristic
	frontier := containers.NewMinHeap[int64]()
	heap.Push(frontier, int64(heuristic(start))<<32)

	for frontier.Len() > 0 {
		node := nodes[int(heap.Pop(frontier).(int64)&0xffffffff)]

		if fewest, seen := fewestMoves[key(node.state)]; seen && fewest < node.moves {
			continue
		}

		if heuristic(node.state) == 0 {
			return node.moves, nil
		}

		for direction := range directions {
			next := move(node.state, direction)
			nextKey := key(next)

			if fewest, seen := fewestMoves[nextKey]; seen && fewest <= node.moves+1 {
				continue
			}

			fewestMoves[nextKey] = node.moves + 1
			nodes = append(nodes, search{state: next, moves: node.moves + 1})

			heap.Push(frontier, int64(node.moves+1+heuristic(next))<<32|int64(len(nodes)-1))
		}
	}

	return 0, fmt.Errorf("no sequence of instructions gets every robot into a shelter")
}

// ProductOfMinBroadcastInstructions is ProductOfMinRobotInstructions for
// broadcast mode, where every instruction goes to all of a region's robots.
func ProductOfMinBroadcastInstructions(r io.Reader) (int, error) {
	regions, err := parseRobotRegions(r)
	if err != nil {
		return 0, err
	}

	product := 1

	for i, region := range regions {
		instructions, err := region.broadcastMinInstructions()
		if err != nil {
			return 0, fmt.Errorf("region %d: %w", i+1, err)
		}

		product *= instructions
	}

	return product, nil
}
