package main

import "math"

func calculateTurns(
	paths [][]string,
	numTrains int,
) int {
	if len(paths) == 0 {
		return math.MaxInt
	}

	trainsOnPath := make([]int, len(paths))

	for train := 0; train < numTrains; train++ {
		bestPath := 0
		bestScore :=
			len(paths[0]) - 1 +
				trainsOnPath[0]

		for pathIndex := 1; pathIndex < len(paths); pathIndex++ {
			score :=
				len(paths[pathIndex]) - 1 +
					trainsOnPath[pathIndex]

			if score < bestScore {
				bestPath = pathIndex
				bestScore = score
			}
		}

		trainsOnPath[bestPath]++
	}

	totalTurns := 0

	for pathIndex, trainCount := range trainsOnPath {
		if trainCount == 0 {
			continue
		}

		pathLength := len(paths[pathIndex]) - 1
		pathTurns := pathLength + trainCount - 1

		if pathTurns > totalTurns {
			totalTurns = pathTurns
		}
	}

	return totalTurns
}

func copyPaths(paths [][]string) [][]string {
	result := make([][]string, len(paths))

	for index := range paths {
		result[index] = append(
			[]string(nil),
			paths[index]...,
		)
	}

	return result
}

func FindBestPaths(
	graph *NetworkGraph,
	start string,
	end string,
	numTrains int,
) [][]string {
	network := buildFlowNetwork(
		graph,
		start,
		end,
		numTrains,
	)

	potential := make(map[string]int)

	for node := range network.Graph {
		potential[node] = 0
	}

	bestTurns := math.MaxInt
	var bestPaths [][]string

	for flow := 1; flow <= numTrains; flow++ {
		previousNode, previousEdge, found :=
			findShortestResidualPath(
				network.Graph,
				network.Source,
				network.Sink,
				potential,
			)

		if !found {
			break
		}

		augmentFlow(
			network.Graph,
			network.Source,
			network.Sink,
			previousNode,
			previousEdge,
		)

		paths := extractPaths(
			network,
			start,
			end,
		)

		if len(paths) != flow {
			continue
		}

		turns := calculateTurns(paths, numTrains)

		if turns < bestTurns {
			bestTurns = turns
			bestPaths = copyPaths(paths)
		}
	}

	return bestPaths
}