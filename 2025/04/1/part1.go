package main

import (
	"bufio"
	"fmt"
	"os"
)

const Paper = byte('@')
const Threshold = 4

func IsAccessible(grid []string, i int, j int) bool {
	rows := len(grid)
	cols := len(grid[0])
	count := 0 // of surrounding paper rolls
	if i > 0 && grid[i-1][j] == Paper {
		count += 1 // top
	}
	if i < rows-1 && grid[i+1][j] == Paper {
		count += 1 // bottom
	}
	if j > 0 && grid[i][j-1] == Paper {
		count += 1 // left
	}
	if j < cols-1 && grid[i][j+1] == Paper {
		count += 1 // right
	}
	if (i > 0 && j > 0) && grid[i-1][j-1] == Paper {
		count += 1 // top left
	}
	if (i > 0 && j < cols-1) && grid[i-1][j+1] == Paper {
		count += 1 // top right
	}
	if (i < rows-1 && j > 0) && grid[i+1][j-1] == Paper {
		count += 1 // bottom left
	}
	if (i < rows-1 && j < cols-1) && grid[i+1][j+1] == Paper {
		count += 1 // bottom right
	}
	return count < Threshold
}

func CountAccessibleRolls(grid []string) int {
	var count int
	for i, row := range grid {
		for j, cell := range row {
			if cell == rune(Paper) && IsAccessible(grid, i, j) {
				count += 1
			}
		}
	}
	return count
}

func main() {
	var grid []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		grid = append(grid, scanner.Text())
	}
	result := CountAccessibleRolls(grid)
	fmt.Println(result)
}
