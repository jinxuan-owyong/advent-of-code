package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Interval struct {
	Start int
	End   int
}

func MergeIntervals(intervals []Interval) []Interval {
	if len(intervals) <= 1 {
		return intervals
	}
	slices.SortFunc(intervals, func(a, b Interval) int {
		if a.Start == b.Start {
			return a.End - b.End
		}
		return a.Start - b.Start
	})
	var result []Interval
	curr := intervals[0]
	for _, next := range intervals[1:] {
		if curr.End < next.Start {
			result = append(result, curr)
			curr = next
		}
		curr = Interval{min(curr.Start, next.Start), max(curr.End, next.End)}
	}
	return append(result, curr)
}

func IsInIntervals(intervals []Interval, target int) bool {
	i, j := 0, len(intervals)-1
	for i <= j {
		mid := i + (j-i)/2
		if target >= intervals[mid].Start && target <= intervals[mid].End {
			return true
		} else if target < intervals[mid].Start {
			j = mid - 1
		} else if target > intervals[mid].End {
			i = mid + 1
		} else {
			panic("should not execute")
		}
	}
	return false
}

func CountFresh(freshRanges []Interval, available []int) int {
	mergedRanges := MergeIntervals(freshRanges)
	fresh := 0
	for _, id := range available {
		if IsInIntervals(mergedRanges, id) {
			fresh += 1
		}
	}
	return fresh
}

func main() {
	var freshRanges []Interval
	var available []int
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}
		r := strings.Split(line, "-") // ranges are inclusive
		start, err := strconv.Atoi(r[0])
		if err != nil {
			log.Panicf("invalid input %s", r)
		}
		end, err := strconv.Atoi(r[1])
		if err != nil {
			log.Panicf("invalid input %s", r)
		}
		freshRanges = append(freshRanges, Interval{start, end})
	}
	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			log.Panicf("invalid input %s", line)
		}
		available = append(available, id)
	}
	result := CountFresh(freshRanges, available)
	fmt.Println(result)
}
