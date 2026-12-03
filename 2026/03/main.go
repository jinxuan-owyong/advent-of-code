package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"

	"github.com/jinxuan-owyong/advent-of-code/go/util"
)

const (
	tree   = '#'
	ground = '.'
)

type ForestMap [][]byte

func (grid ForestMap) isTree(x, y int) bool {
	maxWidth := len(grid[0])
	invalidStart := x < 0 || y < 0
	exceedWidth := x >= maxWidth
	exceedHeight := y >= maxWidth
	if invalidStart || exceedWidth || exceedHeight {
		return false
	}
	return grid[x][y] == tree
}

// width is the distance to next tree
func (grid ForestMap) isSquare(i, j, width, offset int) bool {
	x1, y1 := i, j+offset
	x2, y2 := i+offset, j+width
	x3, y3 := i+width, j+width-offset
	x4, y4 := i+width-offset, j
	topLeft := grid.isTree(x1, y1)
	topRight := grid.isTree(x2, y2)
	botRight := grid.isTree(x3, y3)
	botLeft := grid.isTree(x4, y4)
	result := topLeft && topRight && botLeft && botRight
	if result {
		slog.Debug(
			"isSquare",
			"i", i, "j", j, "width", width, "offset", offset,
			"coords", fmt.Sprintf("(%d %d) (%d %d) (%d %d) (%d %d)", x1, y1, x2, y2, x4, y4, x3, y3),
		)
	}
	return result
}

func countSquares(grid ForestMap, rotate bool) int {
	maxWidth := len(grid[0])
	numSquares := 0
	for i := range maxWidth {
		for j := range maxWidth {
			if rotate {
				for k := 1; k <= maxWidth; k += 1 {
					// rotate by at most k-1 times without duplicates
					for offset := 0; offset < k; offset += 1 {
						if grid.isSquare(i, j, k, offset) {
							numSquares += 1
						}
					}
				}
			} else {
				// search squares up to k+1 width
				for k := 1; k <= maxWidth; k += 1 {
					if grid.isSquare(i, j, k, 0) {
						numSquares += 1
					}
				}
			}
		}
	}
	return numSquares
}

func main() {
	util.CheckLogLevel()
	scanner := bufio.NewScanner(os.Stdin)
	grid := [][]byte{}
	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, []byte(line))
	}
	if err := scanner.Err(); err != nil {
		slog.Error("failed to scan", "error", err)
	}
	result1 := countSquares(grid, false)
	slog.Info("result1", "data", result1)
	result2 := countSquares(grid, true)
	slog.Info("result2", "data", result2)
}
