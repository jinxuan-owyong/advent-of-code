package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"slices"
	"strconv"

	"github.com/jinxuan-owyong/advent-of-code/go/util"
)

func count(idList []int, mostCommon bool) []int {
	occurrences := make(map[int]int)
	for _, id := range idList {
		occurrences[id] += 1 // default 0
	}
	slog.Debug("got", "occurrences", fmt.Sprint(occurrences))
	resPairs := util.ToPairs(maps.All(occurrences))
	if mostCommon {
		// count, id desc
		slices.SortFunc(resPairs, func(a, b []int) int {
			return cmp.Or(
				cmp.Compare(b[1], a[1]),
				cmp.Compare(b[0], a[0]),
			)
		})
	} else {
		// count, id asc
		slices.SortFunc(resPairs, func(a, b []int) int {
			return cmp.Or(
				cmp.Compare(a[1], b[1]),
				cmp.Compare(a[0], b[0]),
			)
		})
	}
	slog.Debug("got", "resPairs", fmt.Sprint(resPairs))
	if len(resPairs) > 3 {
		resPairs = resPairs[:3]
	}
	res := []int{}
	for _, v := range resPairs {
		res = append(res, v[0])
	}
	return res
}

func calculateResult(commonIDs []int) int {
	result := 1
	for _, id := range commonIDs {
		result *= id
	}
	return result
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	idList := []int{}
	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			slog.Error("failed to parse id", "error", err.Error())
		}
		idList = append(idList, id)
	}
	if err := scanner.Err(); err != nil {
		slog.Error("failed to scan", "error", err)
	}
	mostCommonIDs := count(idList, true)
	mostResult := calculateResult(mostCommonIDs)
	slog.Info("results", "most", mostResult)

	leastCommonIDs := count(idList, false)
	leastResult := calculateResult(leastCommonIDs)
	slog.Info("results", "least", leastResult)
}
