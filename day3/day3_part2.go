package main

import (
	"bufio"
	// "cmp"
	"fmt"
	// "maps"
	"os"
	// "slices"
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
	//fmt.Println(string(data))

	matrix := make([][]int, 0)

	// 141 wide, 141 down
	// you only need to go through half of it (and middle if odd) - and only look down for squares since above will already be computed
	// top row looks at outer square
	// second row looks at next biggest square
	scanner := bufio.NewScanner(data)
	for scanner.Scan() {
		line := scanner.Text()
		row := make([]int, len(line))
		for i, ch := range line {
			if ch == '#' {
				row[i] = 1
			}
		}
		matrix = append(matrix, row)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println(err)
		return
	}

	printGrid(matrix)

	square_count := 0
	for i, row := range matrix[:len(matrix)-1] {
		for j := range row {
			if matrix[i][j] == 1 {
				square_count += checkSquares(matrix, i, j)
			}
		}
	}
	fmt.Println(square_count)
}

func checkSquares(matrix [][]int, i, j int) int {
	// increment right until we find another tree then check corners
	// but now we need to check to see not the corners but the distance is equal amongst the points
	// (i, j) is the 1st corner. Try every 2nd corner that is `offset` rows down
	// and `dc` columns right (offset >= 0, dc >= 1). Rotating that step 90° gives
	// "dc rows down, offset columns left", which leads to the 3rd and 4th corners.
	// Each square is found exactly once, from exactly one of its corners.
	initial_i := i
	initial_j := j
	square_count := 0
	for offset := 0; initial_i+offset < len(matrix); offset++ {
		for dc := 1; initial_j+dc < len(matrix[initial_i]); dc++ {
			i := initial_i + offset // 2nd corner
			j := initial_j + dc

			// the 3rd and 4th corners must stay inside the grid
			if i+dc >= len(matrix) || initial_j-offset < 0 {
				continue
			}

			if matrix[i][j] == 1 && // 2nd corner
				matrix[i+dc][j-offset] == 1 && // 3rd corner
				matrix[initial_i+dc][initial_j-offset] == 1 { // 4th corner
				square_count++
			}
		}
	}
	return square_count
}

func printGrid(matrix [][]int) {
	// print the grid compactly, one row per line
	for _, row := range matrix {
		for _, v := range row {
			fmt.Print(v)
		}
		fmt.Println()
	}
}
