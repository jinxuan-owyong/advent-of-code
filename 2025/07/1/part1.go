package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

const Start = byte('S')
const Split = byte('^')
const Beam = byte('|')

func SplitBeams(grid [][]byte) int {
	// create starting beam
	rows, cols := len(grid), len(grid[0])
	s := slices.Index(grid[0], Start)
	grid[1][s] = Beam

	curr := []int{s} // beam positions at current i
	i := 1
	count := 0
	for i < rows-1 {
		for _, j := range curr {
			if grid[i+1][j] == Split {
				count += 1
				if j > 0 {
					grid[i+1][j-1] = Beam
				}
				if j < cols-1 {
					grid[i+1][j+1] = Beam
				}
			} else {
				grid[i+1][j] = Beam
			}
		}
		next := []int{}
		for j := range cols {
			if grid[i+1][j] == Beam {
				next = append(next, j)
			}
		}
		curr = next
		i += 1
	}
	for _, row := range grid {
		fmt.Println(string(row))
	}
	return count
}

func main() {
	var grid [][]byte
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		grid = append(grid, []byte(scanner.Text()))
	}
	result := SplitBeams(grid)
	fmt.Println(result)
}
