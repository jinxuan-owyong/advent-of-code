package main

import (
	"bufio"
	"log/slog"
	"os"
	"slices"

	"github.com/jinxuan-owyong/advent-of-code/go/util"
)

const numWaypoints = 6

var waypointsToPos = map[byte]int8{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

type Robot struct {
	current    byte // initially 'r'
	totalSteps uint64
}

func (r *Robot) step(target byte) {
	currentIdx := waypointsToPos[byte(r.current)]
	targetIdx := waypointsToPos[byte(target)]
	if targetIdx <= currentIdx {
		targetIdx += 6
	}
	forwardSteps := uint64(targetIdx) - uint64(currentIdx)
	r.totalSteps += forwardSteps
	r.current = target
	slog.Debug("found next waypoint", "current", string(target), "steps", forwardSteps, "total", r.totalSteps)
}

func optimiseProgram(program []byte) []byte {
	// repeat same waypoint
	// go to the next furthest waypoint (in reverse order)
	greedy := []byte{'r', 'v', 'b', 'g', 'y', 'o'}
	occurrences := make(map[byte]int, numWaypoints)
	for _, waypoint := range program {
		occurrences[waypoint] += 1
	}
	result := []byte{}
	for _, waypoint := range greedy {
		result = append(result, slices.Repeat([]byte{waypoint}, occurrences[waypoint])...)
	}
	return result
}

func calculateDistance(program []byte, optimise bool) uint64 {
	robot := Robot{current: 'r'}
	if optimise {
		program = optimiseProgram(program)
	}
	slog.Info("calculateDistance", "program", program)
	for _, c := range program {
		robot.step(c)
	}
	return robot.totalSteps
}

func main() {
	util.CheckLogLevel()
	scanner := bufio.NewScanner(os.Stdin)
	var program []byte
	for scanner.Scan() {
		line := scanner.Text()
		program = []byte(line)
	}
	if err := scanner.Err(); err != nil {
		slog.Error("failed to scan", "error", err)
	}
	result1 := calculateDistance(program, false)
	slog.Info("result1", "data", result1)
	result2 := calculateDistance(program, true)
	slog.Info("result2", "data", result2)
}
