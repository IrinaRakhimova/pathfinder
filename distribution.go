package main

func bestPathIndex(paths [][]string, assigned []int) int {
	best := 0
	bestFinish := len(paths[0]) - 1 + assigned[0]

	for index := 1; index < len(paths); index++ {
		finish := len(paths[index]) - 1 + assigned[index]
		if finish < bestFinish {
			best = index
			bestFinish = finish
		}
	}
	return best
}

func assignPaths(paths [][]string, numTrains int) []int {
	assignments := make([]int, numTrains)
	loads := make([]int, len(paths))

	for train := 0; train < numTrains; train++ {
		pathIndex := bestPathIndex(paths, loads)
		assignments[train] = pathIndex
		loads[pathIndex]++
	}
	return assignments
}

func assignTrainIDs(paths [][]string, numTrains int) [][]int {
	queues := make([][]int, len(paths))

	for trainIndex, pathIndex := range assignPaths(paths, numTrains) {
		trainID := trainIndex + 1
		queues[pathIndex] = append(queues[pathIndex], trainID)
	}
	return queues
}

func completionTurns(paths [][]string, numTrains int) int {
	loads := make([]int, len(paths))
	for _, pathIndex := range assignPaths(paths, numTrains) {
		loads[pathIndex]++
	}

	maxTurns := 0

	for pathIndex, load := range loads {
		if load == 0 {
			continue
		}
		turns := len(paths[pathIndex]) + load - 2
		if turns > maxTurns {
			maxTurns = turns
		}
	}
	return maxTurns
}
