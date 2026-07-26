package main

import (
	"fmt"
	"os"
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

		occupied := make(map[string]bool)
		usedTracks := make(map[string]bool)
		movedThisTurn := make(map[*Train]bool)

		// Record stations occupied at the beginning of the turn.
		for _, t := range trains {
			if !t.Finished && t.PathIdx > 0 {
				currentStation := t.Path[t.PathIdx]
				occupied[currentStation] = true
			}
		}

		// Make repeated passes during this turn.
		for {
			madeProgress := false

			for _, t := range trains {
				if t.Finished || movedThisTurn[t] {
					continue
				}

				currentStation := t.Path[t.PathIdx]
				nextStation := t.Path[t.PathIdx+1]
				track := getEdgeKey(currentStation, nextStation)

				stationAvailable :=
					nextStation == endstation ||
						!occupied[nextStation]

				trackAvailable := !usedTracks[track]

				if !stationAvailable || !trackAvailable {
					continue
				}

				// Vacate the current intermediate station.
				if t.PathIdx > 0 {
					delete(occupied, currentStation)
				}

				// Move the train.
				t.PathIdx++
				movedThisTurn[t] = true
				usedTracks[track] = true
				madeProgress = true

				turnMoves = append(
					turnMoves,
					fmt.Sprintf("T%d-%s", t.Id, nextStation),
				)

				if nextStation == endstation {
					t.Finished = true
					finishedCount++
				} else {
					occupied[nextStation] = true
				}
			}

			if !madeProgress {
				break
			}
		}

		// No movement means the simulation cannot continue.
		if len(turnMoves) == 0 {
			fmt.Fprintln(os.Stderr, "Error: train movement deadlock")
			return
		}

		fmt.Println(strings.Join(turnMoves, " "))
	}
}
