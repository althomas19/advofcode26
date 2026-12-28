package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	example := []string{"9", "*9", "/2", "1->9", "oct", "bksp"}
	fmt.Println("example:", part2(example), "(expected 35332647)")

	nums := []string{"7", "*5", "1->9", "/3", "oct", "0->5", "9", "*9", "bksp"}
	fmt.Println("answer:", part2(nums))
}

// part2 walks every value reachable from 0 (DFS over displayed values) and
// returns the sum of the distinct values. The screen holds at most 4 digits,
// so a press that would exceed 9999 does nothing.
func part2(buttons []string) int {
	visited := map[int]bool{0: true}
	stack := []int{0}

	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		for _, b := range buttons {
			next := executeMove(b, cur)
			if next > 9999 || visited[next] {
				continue // over 4 digits = button does nothing; or already seen
			}
			visited[next] = true
			stack = append(stack, next)
		}
	}

	sum := 0
	for v := range visited {
		sum += v
	}
	return sum
}

// executeMove applies one button press. The 4-digit limit is handled by
// part2, so this returns the raw result.
func executeMove(cmd string, current int) int {
	switch {
	case cmd == "oct":
		val, _ := strconv.Atoi(strconv.FormatInt(int64(current), 8))
		return val
	case cmd == "bksp":
		return current / 10
	case strings.Contains(cmd, "->"):
		// [A->B]: replace every A in the displayed digits with B
		from, to, _ := strings.Cut(cmd, "->")
		val, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(current), from, to))
		return val
	case strings.HasPrefix(cmd, "*"):
		a, _ := strconv.Atoi(cmd[1:])
		return current * a
	case strings.HasPrefix(cmd, "/"):
		a, _ := strconv.Atoi(cmd[1:])
		return current / a
	default:
		// [A]: append A's digits (or replace a displayed 0)
		val, _ := strconv.Atoi(strconv.Itoa(current) + cmd)
		if current == 0 {
			val, _ = strconv.Atoi(cmd)
		}
		return val
	}
}
