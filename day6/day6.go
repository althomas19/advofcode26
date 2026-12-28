package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	// "strings"
)

type Light struct {
	Value       int
	Connections []*Light // pointer to other obj
}

func (l *Light) addConn(light *Light) {
	l.Connections = append(l.Connections, light)
}

func (l Light) String() string {
	conns := []int{}
	for _, conn := range l.Connections {
		conns = append(conns, conn.Value)
	}
	return fmt.Sprint("Value: ", l.Value, " Conns: ", conns)
}

func mustInts(strs []string) []int {
	ints := make([]int, len(strs))
	for i, s := range strs {
		n, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		ints[i] = n
	}
	return ints
}

func main() {
	data, err := os.Open("input_mini.txt")
	// data, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer data.Close()

	// Each line of text contains the ID of a light, a dash, and then a comma-separated list
	//   of other light IDs that the first light is connected to

	// build graph with nodes
	// then find the one with the greatest amount of connections which has to be middle
	airfield := make(map[int]*Light)
	scanner := bufio.NewScanner(data)

	for scanner.Scan() {
		line := scanner.Text()
		first := strings.Split(line, "-")
		firstN, _ := strconv.Atoi(first[0])
		other := strings.Split(first[1], ",")
		processConnection(airfield, firstN, mustInts(other))
	}
	// fmt.Println(airfield)

	// now take the node with the > amount of connections
	// ahhh this doesnt work... bc on a larger grid theres multiple "middles"
	// if you start from the corner and then BFS to the opposite corner you
	// guarnatee to hit the middle one

	// save 4 corners
	// then BFS from one corner to all 3, one with greatest dist is expected
	corners := []int{}
	for key, val := range airfield {
		if len(val.Connections) == 2 {
			corners = append(corners, key)
		}
	}
	fmt.Println("Corners: ", corners)

	// BFS from each corner -> distance from that corner to every light
	dists := []map[int]int{}
	for _, c := range corners {
		dists = append(dists, bfs(airfield, c))
	}

	// the middle is the light that is the same distance from every corner
	// so for each light in our map, lookup the corners distance to see if they =
	for id := range airfield {
		d := dists[0][id]
		same := true
		for _, dist := range dists[1:] {
			if dist[id] != d {
				same = false
				break
			}
		}
		if same {
			fmt.Println("Middle of airfield: ", id, "(", d, "steps from each corner )")
		}
	}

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

func processConnection(airfield map[int]*Light, startLight int, lightsToConnect []int) {
	// fmt.Println(airfield, startLight, lightsToConnect)
	if start, exists := airfield[startLight]; exists {
		addLightToAirfield(airfield, start, lightsToConnect)
	} else {
		newLight := &Light{Value: startLight}
		airfield[startLight] = newLight
		addLightToAirfield(airfield, newLight, lightsToConnect)
	}
}

func addLightToAirfield(airfield map[int]*Light, light *Light, lightsToConnect []int) {
	for _, lightToConn := range lightsToConnect {
		if conn, exists := airfield[lightToConn]; exists {
			// fmt.Println("Adding conn already exists in map for ", lightToConn, ". Added to ", light.Value)
			// fmt.Println("value of lookup: ", conn)
			light.addConn(conn)
			conn.addConn(light)
		} else {
			l := &Light{Value: lightToConn, Connections: []*Light{light}}
			airfield[lightToConn] = l
			airfield[light.Value].addConn(l)
		}
	}
}
