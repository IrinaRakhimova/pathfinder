package main

import (
	"fmt"
	"sort"
	"strings"
)

// ActiveTrain represents a train currently moving through intermediate stations
type ActiveTrain struct {
	ID      int
	Path    []string
	PathIdx int // Index in Path (0 = start station, len-1 = end station)
}

type move struct {
	trainID int
	station string
}

// DistributeAndSimulate manages optimal train distribution and turn-by-turn simulation
func DistributeAndSimulate(paths [][]string, numTrains int, startStation, endStation string) {
	// 1. Assign trains (T1, T2, ... TN) to paths to minimize total turns
	pathQueues := make([][]int, len(paths))

	for i := 1; i <= numTrains; i++ {
		bestP := 0
		bestScore := (len(paths[0]) - 1) + len(pathQueues[0])

		for p := 1; p < len(paths); p++ {
			score := (len(paths[p]) - 1) + len(pathQueues[p])
			if score < bestScore {
				bestScore = score
				bestP = p
			}
		}
		pathQueues[bestP] = append(pathQueues[bestP], i)
	}

	// 2. Run simulation turn-by-turn
	var activeTrains []*ActiveTrain
	finishedCount := 0

	for finishedCount < numTrains {
		var turnMoves []move
		occupiedNext := make(map[string]bool)
		usedTracksThisTurn := make(map[string]bool)

		var remainingActive []*ActiveTrain

		// A. Process trains already on the tracks
		for _, t := range activeTrains {
			currStation := t.Path[t.PathIdx]
			nextStation := t.Path[t.PathIdx+1]
			edgeKey := getEdgeKey(currStation, nextStation)

			// Train can move if track is unused AND next station is free (or is end station)
			if !usedTracksThisTurn[edgeKey] && (nextStation == endStation || !occupiedNext[nextStation]) {
				t.PathIdx++
				usedTracksThisTurn[edgeKey] = true

				turnMoves = append(turnMoves, move{trainID: t.ID, station: nextStation})

				if nextStation == endStation {
					finishedCount++ // Train reached destination
				} else {
					occupiedNext[nextStation] = true
					remainingActive = append(remainingActive, t)
				}
			} else {
				// Train cannot move this turn; stays put at currStation
				occupiedNext[currStation] = true
				remainingActive = append(remainingActive, t)
			}
		}
		activeTrains = remainingActive

		// B. Try launching new trains from Start Station for each path
		for p := 0; p < len(paths); p++ {
			if len(pathQueues[p]) == 0 {
				continue
			}

			firstStation := paths[p][1]
			edgeKey := getEdgeKey(startStation, firstStation)

			// Launch if track is unused AND first station is free (or is end station)
			if !usedTracksThisTurn[edgeKey] && (firstStation == endStation || !occupiedNext[firstStation]) {
				trainID := pathQueues[p][0]
				pathQueues[p] = pathQueues[p][1:]

				usedTracksThisTurn[edgeKey] = true
				turnMoves = append(turnMoves, move{trainID: trainID, station: firstStation})

				if firstStation == endStation {
					finishedCount++ // Reached end immediately
				} else {
					occupiedNext[firstStation] = true
					activeTrains = append(activeTrains, &ActiveTrain{
						ID:      trainID,
						Path:    paths[p],
						PathIdx: 1,
					})
				}
			}
		}

		// C. Print turn moves sorted strictly by Train ID (e.g. T1-victoria T2-euston)
		if len(turnMoves) > 0 {
			sort.Slice(turnMoves, func(i, j int) bool {
				return turnMoves[i].trainID < turnMoves[j].trainID
			})

			var moveStrings []string
			for _, m := range turnMoves {
				moveStrings = append(moveStrings, fmt.Sprintf("T%d-%s", m.trainID, m.station))
			}
			fmt.Println(strings.Join(moveStrings, " "))
		}
	}
}
