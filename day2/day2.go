package main

import (
	"bufio"
	//"cmp"
	"fmt"
	//"maps"
	"os"
	//"slices"
	//"strconv"
)

func main() {
	data, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer data.Close()

	hash := map[string]int{
		"r+o": 1,
		"r+y": 2,
		"r+g": 3,
		"r+b": 4,
		"r+v": 5,
		"r+r": 6,
		"o+o": 6,
		"o+y": 1,
		"o+g": 2,
		"o+b": 3,
		"o+v": 4,
		"o+r": 5,
		"y+o": 5,
		"y+y": 6,
		"y+g": 1,
		"y+b": 2,
		"y+v": 3,
		"y+r": 4,
		"g+o": 4,
		"g+y": 5,
		"g+g": 6,
		"g+b": 1,
		"g+v": 2,
		"g+r": 3,
		"b+o": 3,
		"b+y": 4,
		"b+g": 5,
		"b+b": 6,
		"b+v": 1,
		"b+r": 2,
		"v+o": 2,
		"v+y": 3,
		"v+g": 4,
		"v+b": 5,
		"v+v": 6,
		"v+r": 1,
	}

	distance := 0
	var line string
	scanner := bufio.NewScanner(data)
	for scanner.Scan() {
		line = scanner.Text()
		// fmt.Println(line[:10])
		current_place := "r"
		for _, char := range line {
			c := string(char)
			// fmt.Println(c)
			lookup := current_place + "+" + string(c)
			distance += hash[lookup]
			current_place = c
		}
	}
	fmt.Println("Total distance of: ", distance)
	//----------------------------------------------- Part 2 -------------------------
	count_map := map[string]int{
		"r": 0,
		"o": 0,
		"y": 0,
		"g": 0,
		"b": 0,
		"v": 0,
	}
	distance = 0
	// create map of 'color' -> remaining_count
	// after each move look up against all color keys with > 0 remaining count and get max dist
	// decrement the chosen max dist  and update current place

	for _, char := range line {
		c := string(char)
		count_map[c] += 1
		// fmt.Println(count_map)
	}

	optimized_dist := 0
	current_place := "r"
	for {
		// fmt.Println(count_map)
		max_val := 0
		max_char := ""
		for char, amt := range count_map {
			if amt > 0 {
				c := string(char)
				lookup := current_place + "+" + string(c)
				distance := hash[lookup]
				if distance > max_val {
					max_val = distance
					max_char = c
				}
			}
		}
		optimized_dist += max_val
		current_place = max_char
		count_map[max_char] -= 1

		// fmt.Println(count_map)
		// now check if we have any to visit left
		total_amt := 0
		for _, val := range count_map {
			total_amt += val
		}
		if total_amt == 0 {
			break
		}
		// break
	}
	fmt.Println("Total rearranged distance of: ", optimized_dist)
}
