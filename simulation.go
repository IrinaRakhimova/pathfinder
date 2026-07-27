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

func getEdgeKey(a, b string) string {
	if a < b {
		return a + "-" + b
	}

	return b + "-" + a
}

func DistributeTrains(
	paths [][]string,
	numTrains int,
) []*Train {
	trains := make([]*Train, numTrains)
	trainsOnPath := make([]int, len(paths))

	for i := 1; i <= numTrains; i++ {
		bestPathIdx := 0
		bestScore :=
			len(paths[0]) - 1 +
				trainsOnPath[0]

		for pathIndex := 1; pathIndex < len(paths); pathIndex++ {
			score :=
				len(paths[pathIndex]) - 1 +
					trainsOnPath[pathIndex]

			if score < bestScore {
				bestScore = score
				bestPathIdx = pathIndex
			}
		}

		trainsOnPath[bestPathIdx]++

		trains[i-1] = &Train{
			Id:       i,
			Path:     paths[bestPathIdx],
			PathIdx:  0,
			Finished: false,
		}
	}

	return trains
}

func SimulateAndPrint(
	trains []*Train,
	endstation string,
) {
	finishedCount := 0
	totalTrains := len(trains)

	for finishedCount < totalTrains {
		var turnMoves []string

		occupiedNext := make(map[string]bool)
		usedTracks := make(map[string]bool)

		for _, t := range trains {
			if t.Finished {
				continue
			}

			currentStation := t.Path[t.PathIdx]
			nextStation := t.Path[t.PathIdx+1]

			track := getEdgeKey(
				currentStation,
				nextStation,
			)

			stationAvailable :=
				nextStation == endstation ||
					!occupiedNext[nextStation]

			trackAvailable := !usedTracks[track]

			if stationAvailable && trackAvailable {
				t.PathIdx++

				usedTracks[track] = true

				turnMoves = append(
					turnMoves,
					fmt.Sprintf(
						"T%d-%s",
						t.Id,
						nextStation,
					),
				)

				if nextStation == endstation {
					t.Finished = true
					finishedCount++
				} else {
					occupiedNext[nextStation] = true
				}
			} else if t.PathIdx > 0 {
				occupiedNext[currentStation] = true
			}
		}

		if len(turnMoves) > 0 {
			fmt.Println(
				strings.Join(turnMoves, " "),
			)
		}
	}
}