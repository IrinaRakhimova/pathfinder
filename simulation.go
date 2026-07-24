package main

import (
	"fmt"
	"strings"
)

type Train struct {
	Id       int
	Path     []string
	PathIdx  int
	Finished bool
}

func DistributeTrains(path [][]string, numTrains int) []*Train {
	trains := make([]*Train, numTrains)
	trainsOnPath := make([]int, len(path))

	for i := 1; i <= numTrains; i++ {
		bestPathIdx := 0
		bestScore := (len(path[0]) - 1) + trainsOnPath[0]

		for p := 1; p < len(path); p++ {
			score := (len(path[p]) - 1) + trainsOnPath[p]
			if score < bestScore {
				bestScore = score
				bestPathIdx = p
			}
		}

		trainsOnPath[bestPathIdx]++
		trains[i-1] = &Train{
			Id:       i,
			Path:     path[bestPathIdx],
			PathIdx:  0,
			Finished: false,
		}
	}

	return trains
}

func SimulateAndPrint(trains []*Train, endstation string) {
	finishedCount := 0
	totalTrains := len(trains)

	for finishedCount < totalTrains {
		var turnMoves []string

		ocuppiedNext := make(map[string]bool)

		for _, t := range trains {
			if t.Finished {
				continue
			}

			nextStation := t.Path[t.PathIdx+1]

			if nextStation == endstation || !ocuppiedNext[nextStation] {
				t.PathIdx++
				turnMoves = append(turnMoves, fmt.Sprintf("Train %d moves to %s", t.Id, nextStation))

				if nextStation == endstation {
					t.Finished = true
					finishedCount++
				} else {
					ocuppiedNext[nextStation] = true
				}
			} else {
				currentStation := t.Path[t.PathIdx]
				if t.PathIdx > 0 {
					ocuppiedNext[currentStation] = true
				}
			}
		}
		if len(turnMoves) > 0 {
			fmt.Println(strings.Join(turnMoves, ", "))
		}
	}
}
