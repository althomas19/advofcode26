//go:build ignore

// Part 2 - standalone, run with: go run day6_part2.go
// (the build tag above keeps it from clashing with day6.go's main)

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Light struct {
	Value       int
	Connections []*Light
}

// Point is a position on the graph paper (or in our own row/col layout)
type Point struct {
	X, Y int
}

// where the puzzle tells us to pin lights 1, 2 and 3
// (mini example: 1 -> {11, 20}, 2 -> {10, 22}, 3 -> {12, 20}, target 7 -> 12,22)
var pins = map[int]Point{
	1: {47, 30},
	2: {29, 59},
	3: {56, 35},
}

const targetLight = 2026

func main() {
	// data, err := os.Open("input_mini.txt")
	data, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer data.Close()

	// build the graph: every line is "id-a,b,c", wires go both ways
	airfield := make(map[int]*Light)
	get := func(id int) *Light {
		if _, ok := airfield[id]; !ok {
			airfield[id] = &Light{Value: id}
		}
		return airfield[id]
	}
	scanner := bufio.NewScanner(data)
	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), "-")
		from, _ := strconv.Atoi(parts[0])
		for _, s := range strings.Split(parts[1], ",") {
			to, _ := strconv.Atoi(s)
			a, b := get(from), get(to)
			a.Connections = append(a.Connections, b)
			b.Connections = append(b.Connections, a)
		}
	}

	// corners are the lights with only 2 wires
	corners := []int{}
	for id, l := range airfield {
		if len(l.Connections) == 2 {
			corners = append(corners, id)
		}
	}

	// --- step 1: give every light a (row, col) in our own orientation ---
	// corner A sits at (0,0). Corner B is the closest other corner (same edge),
	// sitting at (0, side). The opposite corner would be twice as far.
	distA := bfs(airfield, corners[0])
	b := corners[1]
	for _, c := range corners[2:] {
		if distA[c] < distA[b] {
			b = c
		}
	}
	distB := bfs(airfield, b)
	side := distA[b] // 40 for a 41x41 grid

	// dA = row + col
	// dB = row + (side - col)
	// => col = (dA - dB + side) / 2, row = dA - col
	pos := make(map[int]Point) // X = row, Y = col
	for id := range airfield {
		col := (distA[id] - distB[id] + side) / 2
		pos[id] = Point{X: distA[id] - col, Y: col}
	}

	// --- step 2: try all 8 rotations/flips and find the one that fits the pins ---
	for _, swap := range []bool{false, true} {
		for _, sx := range []int{1, -1} {
			for _, sy := range []int{1, -1} {
				turn := func(p Point) Point {
					if swap {
						p.X, p.Y = p.Y, p.X
					}
					return Point{sx * p.X, sy * p.Y}
				}

				// slide so light 1 lands exactly on its pin
				t1 := turn(pos[1])
				shift := Point{pins[1].X - t1.X, pins[1].Y - t1.Y}
				place := func(id int) Point {
					t := turn(pos[id])
					return Point{t.X + shift.X, t.Y + shift.Y}
				}

				// does that also put lights 2 and 3 on their pins?
				if place(2) == pins[2] && place(3) == pins[3] {
					// --- step 3: place the light we care about ---
					p := place(targetLight)
					fmt.Printf("Light %d goes at %d,%d\n", targetLight, p.X, p.Y)
					return
				}
			}
		}
	}
	fmt.Println("no rotation/flip matched the pins :(")
}

// bfs walks out from start one step at a time and returns
// how many steps it takes to reach every light
func bfs(airfield map[int]*Light, start int) map[int]int {
	dist := map[int]int{start: 0} // also acts as our "visited" set
	queue := []int{start}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, next := range airfield[cur].Connections {
			if _, seen := dist[next.Value]; !seen {
				dist[next.Value] = dist[cur] + 1
				queue = append(queue, next.Value)
			}
		}
	}
	return dist
}
