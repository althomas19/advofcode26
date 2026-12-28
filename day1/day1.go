package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	fmt.Println("hello world")
	data, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer data.Close()
	//fmt.Println(string(data))

	hash := make(map[string]int)

	scanner := bufio.NewScanner(data)
	for scanner.Scan() {
		var val = scanner.Text()
		//	fmt.Println(val)
		var str_amt = string(val)
		if val, ok := hash[str_amt]; ok {
			hash[str_amt] = val + 1
		} else {
			hash[str_amt] = 1
		}
	}
	//fmt.Println(hash)
	//for key, val := range hash {
	//	fmt.Println(key, val)
	//}
	//fmt.Println("------------------------------------")
	// Sort keys by order of values
	sortedKeys := slices.SortedFunc(maps.Keys(hash), func(a, b string) int {
		return cmp.Compare(hash[a], hash[b])
	})
	// get last 3 in the array since its ascending sort
	var most_three_mult = 1
	for _, k := range sortedKeys[len(sortedKeys)-3:] {
		fmt.Println(k, " with count:", hash[k])
		var num, _ = strconv.Atoi(k)
		most_three_mult = most_three_mult * num
	}
	fmt.Println("Top 3 multiplied: ", most_three_mult)

	// Get first  3 in the array

	var least_three_mult = 1
	for _, k := range sortedKeys[:3] {
		fmt.Println(k, " with count:", hash[k])
		var num, _ = strconv.Atoi(k)
		least_three_mult = least_three_mult * num
	}

	fmt.Println("Lowest 3 multiplied: ", least_three_mult)
}
