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
	start := j
	square_count := 0
	j++
	for j < len(matrix[i]) && i+(j-start) < len(matrix) {
		size := j - start
		if matrix[i][j] == 1 && matrix[i+size][j] == 1 && matrix[i+size][start] == 1 {
			square_count++
		}
		j++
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
