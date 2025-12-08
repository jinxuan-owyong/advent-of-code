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

type Cell struct {
	Index int
	Count int
}

func SplitBeams(grid [][]byte) int {
	rows, _ := len(grid), len(grid[0])
	s := slices.Index(grid[0], Start)

	curr := make(map[int]int)
	curr[s] = 1
	for i := range rows - 1 {
		// unlike part 1, we cannot simulate the invidivual splits as number of operations grows exponentially
		// instead we keep track of number of beams at each position, which tells us the split increment
		next := make(map[int]int)
		for j, c := range curr {
			if grid[i+1][j] == Split {
				// assume ^ is not at the edge
				next[j-1] += c
				next[j+1] += c
			} else {
				next[j] += c
			}
		}
		curr = next
	}
	count := 0
	for _, n := range curr {
		count += n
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
