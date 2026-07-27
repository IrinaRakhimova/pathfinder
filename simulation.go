package main

import (
	"fmt"
	"strings"
)

type Train struct {
	ID       int
	Path     []string
	PathIdx  int
	Finished bool
}

func DistributeTrains(paths [][]string, numTrains int) []*Train {
	trains := make([]*Train, numTrains)
	trainsOnPath := make([]int, len(paths))

	for i := 1; i <= numTrains; i++ {
		bestPathIdx := 0
		bestScore := (len(paths[0]) - 1) + trainsOnPath[0]

		for p := 1; p < len(paths); p++ {
			score := (len(paths[p]) - 1) + trainsOnPath[p]
			if score < bestScore {
				bestScore = score
				bestPathIdx = p
			}
		}

		trainsOnPath[bestPathIdx]++
		trains[i-1] = &Train{
			ID:       i,
			Path:     paths[bestPathIdx],
			PathIdx:  0,
			Finished: false,
		}
	}

	return trains
}

func SimulateAndPrint(trains []*Train, endStation string) {
	finishedCount := 0
	totalTrains := len(trains)

	for finishedCount < totalTrains {
		var turnMoves []string
		occupiedNext := make(map[string]bool)
		usedTracksThisTurn := make(map[string]bool) // Strictly enforces 1 train per track per turn

		for _, t := range trains {
			if t.Finished {
				continue
			}

			currentStation := t.Path[t.PathIdx]
			nextStation := t.Path[t.PathIdx+1]
			edgeKey := getEdgeKey(currentStation, nextStation)

			// A train can move if:
			// 1. The track hasn't been traversed by another train this turn
			// 2. AND the target station is either the End station OR currently empty
			if !usedTracksThisTurn[edgeKey] && (nextStation == endStation || !occupiedNext[nextStation]) {
				t.PathIdx++
				turnMoves = append(turnMoves, fmt.Sprintf("T%d-%s", t.ID, nextStation))
				usedTracksThisTurn[edgeKey] = true

				if nextStation == endStation {
					t.Finished = true
					finishedCount++
				} else {
					occupiedNext[nextStation] = true
				}
			} else {
				// Train stays put; reserve its station so behind trains can't collide with it
				if t.PathIdx > 0 {
					occupiedNext[currentStation] = true
				}
			}
		}

		if len(turnMoves) > 0 {
			fmt.Println(strings.Join(turnMoves, " "))
		}
	}
}
