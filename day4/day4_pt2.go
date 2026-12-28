package main

import (
	"bufio"
	// "cmp"
	"fmt"
	// "maps"
	"os"
	// "slices"
	// "strings" // only needed by the old tryPermuations
	// "strconv"
)

func main() {
	// data, err := os.Open("input_mini.txt")
	data, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer data.Close()

	// find a string that is repeatble for free
	// rb -> can fill out say r?r??b? with only a cost of 2

	scanner := bufio.NewScanner(data)
	longBarCode := ""
	for scanner.Scan() {
		line := scanner.Text()
		longBarCode += string(line)
	}
	fmt.Println("Total count of: ", findOptimal(longBarCode))
}

// Example: o?o?v?
//
//	pos:  0 1 2 3 4 5
//	char: o ? o ? v ?
//
//	p = 1: one slot gets everything: o ? o ? v ? -> o and v, fail
//	p = 2: slot 0 = pos 0,2,4: o o v -> two colours, fail
//	p = 3: slot 0 = pos 0,3: o ? -> o
//	       slot 1 = pos 1,4: ? v -> v
//	       slot 2 = pos 2,5: o ? -> o
//	       every slot has at most one colour -> answer 3, pattern "ovo"
//
//	ovoovo
//	o?o?v?   matches
//
// The old code never generated "ovo" because it repeats o, so it fell
// through to len(input) = 6.
func findOptimal(input string) int {
	// try the smallest period first, so the first one that fits is optimal
	for p := 1; p <= len(input); p++ {
		if fitsPeriod(input, p) {
			fmt.Println(input, " - ", p)
			return p
		}
	}
	// unreachable: p == len(input) always fits (every offset has 1 char)
	return len(input)
}

// fitsPeriod reports whether input can be made from a repeating pattern of
// length p, treating '?' as "any colour".
func fitsPeriod(input string, p int) bool {
	for r := 0; r < p; r++ {
		var colour byte // 0 = no colour seen yet at this offset
		for i := r; i < len(input); i += p {
			if input[i] == '?' {
				continue
			}
			if colour == 0 {
				colour = input[i]
			} else if colour != input[i] {
				return false // two different colours need the same pattern slot
			}
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// Old approach, kept for reference. It enumerated every pattern of distinct
// colours for each size and tested each one against the input.
// ---------------------------------------------------------------------------

// func findOptimal(input string) int {
// 	// first try to see if array size 1, then 2 etc.
// 	// fmt.Println(input)
// 	arraySize := 1
// 	// get permuations of each starting character + all possible
// 	// combos in the array size
// 	for arraySize <= len(input) {
// 		options := permutations([]string{"r", "o", "y", "g", "b", "v"}, arraySize)
// 		// fmt.Println("in loop", options, "size: ", arraySize)
// 		for _, option := range options {
// 			if tryPermuations(option, input) {
// 				fmt.Println(input, " - ", arraySize)
// 				return arraySize
// 			}
// 		}
// 		arraySize++
// 	}
// 	fmt.Println(input, " - ", arraySize)
// 	return len(input)
// }
//
// func tryPermuations(option []string, input string) bool {
// 	size := len(option)
// 	for i := 0; i < len(input); i += size {
// 		// need to be careful of combos that dont go in evenly
// 		sub := strings.Split(input[i:min(i+size, len(input))], "")
// 		for i, val := range option {
// 			if i >= len(sub) {
// 				return true
// 			} else if val == sub[i] || sub[i] == "?" {
// 				continue
// 			} else {
// 				return false
// 			}
// 		}
// 	}
// 	return true
// }
//
// // permutations returns every ordered selection of arraySize distinct
// // elements from arr (P(n, k)), e.g. size 2 of 6 colours -> 30 results.
// func permutations(arr []string, arraySize int) [][]string {
// 	res := [][]string{}
// 	if arraySize > len(arr) {
// 		return res
// 	}
// 	used := make([]bool, len(arr))
// 	current := make([]string, 0, arraySize)
//
// 	var helper func()
// 	helper = func() {
// 		if len(current) == arraySize {
// 			tmp := make([]string, arraySize)
// 			copy(tmp, current)
// 			res = append(res, tmp)
// 			return
// 		}
// 		for i, val := range arr {
// 			if used[i] {
// 				continue
// 			}
// 			used[i] = true
// 			current = append(current, val)
// 			helper()
// 			current = current[:len(current)-1]
// 			used[i] = false
// 		}
// 	}
// 	helper()
// 	return res
// }
