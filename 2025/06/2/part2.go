package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

type Problem struct {
	Operator rune
	Operands []int
}

// part 1
func Solve(problems []Problem) int {
	total := 0
	for _, p := range problems {
		subtotal := 0
		if p.Operator == '*' {
			subtotal = 1
		}
		for _, op := range p.Operands {
			if p.Operator == '+' {
				subtotal += op
			} else {
				subtotal *= op
			}
		}
		total += subtotal
	}
	return total
}

func ParseInput(puzzle []string) []Problem {
	// each group of inputs is delimited by a column of whitespaces
	// find the delimiter, then read the operands by column
	problems := []Problem{}
	L, R := 0, 0 // two pointers
	for R < len(puzzle[0]) {
		isDelimiter := true
		isLast := R == len(puzzle[0])-1
		for row := range len(puzzle) {
			isDelimiter = isDelimiter && unicode.IsSpace(rune(puzzle[row][R]))
		}
		if isLast {
			R += 1
		}
		if isDelimiter || isLast {
			p := Problem{}
			for i := L; i < R; i++ { // R is whitespace for all
				// read numbers by column
				s := []byte{}
				for row := range len(puzzle) - 1 { // except last row
					s = append(s, puzzle[row][i])
				}
				op, err := strconv.Atoi(strings.TrimSpace(string(s)))
				if err != nil {
					panic(fmt.Sprintf("unexpected number %s", s))
				}
				p.Operands = append(p.Operands, op)
			}
			p.Operator = rune(strings.TrimSpace(puzzle[len(puzzle)-1][L:R])[0])
			problems = append(problems, p)
			L = R + 1
		}
		R += 1
	}
	return problems
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	puzzle := []string{}
	for scanner.Scan() {
		// since we need to account for the whitespaces, the whole input has to be read into memory first
		puzzle = append(puzzle, scanner.Text())
	}
	problems := ParseInput(puzzle)
	result := Solve(problems)
	fmt.Println(result)
}
