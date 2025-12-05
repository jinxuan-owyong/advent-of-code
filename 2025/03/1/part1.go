package main

import (
	"bufio"
	"fmt"
	"os"
)

func FindJoltage(bank []int) int {
	var largest int
	for i, a := range bank {
		for _, b := range bank[i+1:] {
			largest = max(a*10+b, largest)
		}
	}
	return largest
}

func TotalMaximumJoltage(banks [][]int) int {
	var total int
	for _, bank := range banks {
		total += FindJoltage(bank)
	}
	return total
}

func main() {
	var banks [][]int
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		var bank []int
		for _, c := range line {
			bank = append(bank, int(c-'0'))
		}
		banks = append(banks, bank)
	}
	result := TotalMaximumJoltage(banks)
	fmt.Println(result)
}
