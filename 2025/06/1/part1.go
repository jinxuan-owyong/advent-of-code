package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Problem struct {
	Operator rune
	Operands []int
}

func Solve(problems map[int]Problem) int {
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

func IsOperator(r string) bool {
	return len(r) == 1 && (r[0] == '+' || r[0] == '*')
}

func main() {
	problems := make(map[int]Problem)
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		i := 0
		for op := range strings.SplitSeq(scanner.Text(), " ") {
			if len(op) > 0 {
				if IsOperator(op) {
					if p, ok := problems[i]; ok {
						p.Operator = rune(op[0])
						problems[i] = p
					} else {
						panic("unexpected value")
					}
				} else {
					n, err := strconv.Atoi(op)
					if err != nil {
						panic(fmt.Sprintf("invalid operand %s", op))
					}
					if p, ok := problems[i]; ok {
						p.Operands = append(p.Operands, n)
						problems[i] = p
					} else {
						problems[i] = Problem{Operands: []int{n}}
					}
				}
				i += 1
			}
		}
	}
	result := Solve(problems)
	fmt.Println(result)
}
