package main

import (
	// "bufio"
	// "cmp"
	"fmt"
	// "maps"
	// "os"
	// "slices"
	"strconv"
	"strings"
)

func main() {
	nums := []string{"9", "*9", "/2", "1->9", "oct", "bksp"}
	// nums := []string{"7", "*5", "1->9", "/3", "oct", "0->5", "9", "*9", "bksp"}
	// for part 2 you need to do a DFS or something starting from each node
	perms := permutations(nums, 4)
	perms = append(perms, permutations(nums, 3)...)
	perms = append(perms, permutations(nums, 2)...)
	perms = append(perms, permutations(nums, 1)...)

	set := make(map[int]string)

	// todo may need to try 2 and 1 also...
	// perms := [][]string{
	// 	{"9", "9", "oct"},
	// 	{"9", "oct", "9"},
	// 	{"9", "/2", "/2"},
	// }
	for _, cmd := range perms {
		currentTotal := 0
		for _, el := range cmd {
			currentTotal = executeMove(el, currentTotal)
		}
		fmt.Println("total: ", currentTotal, " cmd: ", cmd)
		set[currentTotal] = ""
	}

	tot := 0
	for key, _ := range set {
		tot += key
	}
	fmt.Println(tot)
	// 25386 for part 1
}

func executeMove(cmd string, current int) int {
	fmt.Println(cmd, current)
	switch {
	case cmd == "oct":
		val, _ := strconv.Atoi(strconv.FormatInt(int64(current), 8))
		if val > 9999 {
			val = current
		}
		return val
	case cmd == "bksp":
		if current < 10 {
			return 0
		}
		return current / 10
	case strings.Contains(cmd, "->"):
		// [A->B]: replace every A in the displayed digits with B
		from, to, _ := strings.Cut(cmd, "->")
		s := strings.ReplaceAll(strconv.Itoa(current), from, to)
		val, _ := strconv.Atoi(s)
		return val
	case strings.HasPrefix(cmd, "*"):
		a, _ := strconv.Atoi(cmd[1:])
		if current*a > 9999 {
			return current
		} else {
			return current * a
		}
	case strings.HasPrefix(cmd, "/"):
		a, _ := strconv.Atoi(cmd[1:])
		return current / a
	default:
		// [A]: append A's digits (or replace a displayed 0)
		if current == 0 {
			val, _ := strconv.Atoi(cmd)
			return val
		}
		val, _ := strconv.Atoi(strconv.Itoa(current) + cmd)
		return val
	}
}

// permutations returns every ordered selection of arraySize elements from
// arr, with elements allowed to repeat (n^k), e.g. size 2 of 6 -> 36 results.
func permutations(arr []string, arraySize int) [][]string {
	res := [][]string{}
	current := make([]string, 0, arraySize)

	var helper func()
	helper = func() {
		if len(current) == arraySize {
			tmp := make([]string, arraySize)
			copy(tmp, current)
			res = append(res, tmp)
			return
		}
		for _, val := range arr {
			current = append(current, val)
			helper()
			current = current[:len(current)-1]
		}
	}
	helper()
	return res
}
