package main

import "math"

func buildFlowNetwork(graph *NetworkGraph, start, end string) *flowNetwork {
	network := newFlowNetwork()

	for name := range graph.Stations {
		network.registerStation(name)
		if name != start && name != end {
			network.addEdge(inNode(name), outNode(name), 1)
		}
	}

	for fromName, station := range graph.Stations {
		for _, neighbor := range station.Neighbors {
			network.addEdge(
				flowFromNode(fromName, start, end),
				flowToNode(neighbor.Name, start, end),
				1,
			)
		}
	}
	return network
}

func findBestPaths(graph *NetworkGraph, start, end string, numTrains int) [][]string {
	network := buildFlowNetwork(graph, start, end)
	var bestPaths [][]string
	bestTurns := math.MaxInt

	for {
		parents, found := findAugmentingPath(network, start, end)
		if !found {
			break
		}

		augmentPath(network, parents, start, end)
		paths := extractFlowPaths(network, start, end)
		if len(paths) == 0 {
			continue
		}

		turns := completionTurns(paths, numTrains)
		if turns < bestTurns {
			bestTurns = turns
			bestPaths = clonePaths(paths)
		}
	}
	return bestPaths
}

func findAugmentingPath(network *flowNetwork, start, end string) (map[string]string, bool) {
	parents := make(map[string]string)
	visited := map[string]bool{start: true}
	queue := []string{start}

	for head := 0; head < len(queue); head++ {
		current := queue[head]
		if current == end {
			return parents, true
		}

		for _, neighbor := range network.adjacent[current] {
			if visited[neighbor] || network.residualCapacity(current, neighbor) <= 0 {
				continue
			}
			visited[neighbor] = true
			parents[neighbor] = current
			queue = append(queue, neighbor)
		}
	}
	return nil, false
}

func augmentPath(network *flowNetwork, parents map[string]string, start, end string) {
	for current := end; current != start; {
		previous := parents[current]
		network.augment(previous, current)
		current = previous
	}
}

func extractFlowPaths(network *flowNetwork, start, end string) [][]string {
	remaining := positiveFlow(network)
	var paths [][]string

	for {
		parents, found := findPositiveFlowPath(remaining, start, end)
		if !found {
			return paths
		}

		rawPath := consumeFlowPath(remaining, parents, start, end)
		paths = append(paths, cleanFlowPath(network, rawPath))
	}
}

func positiveFlow(network *flowNetwork) map[string]map[string]int {
	result := make(map[string]map[string]int)
	for from, destinations := range network.flow {
		result[from] = make(map[string]int)
		for to, flow := range destinations {
			if flow > 0 {
				result[from][to] = flow
			}
		}
	}
	return result
}

func findPositiveFlowPath(
	flow map[string]map[string]int,
	start, end string,
) (map[string]string, bool) {
	parents := make(map[string]string)
	visited := map[string]bool{start: true}
	queue := []string{start}

	for head := 0; head < len(queue); head++ {
		current := queue[head]
		if current == end {
			return parents, true
		}
		for neighbor, amount := range flow[current] {
			if amount <= 0 || visited[neighbor] {
				continue
			}
			visited[neighbor] = true
			parents[neighbor] = current
			queue = append(queue, neighbor)
		}
	}
	return nil, false
}

func consumeFlowPath(
	flow map[string]map[string]int,
	parents map[string]string,
	start, end string,
) []string {
	reversed := []string{end}
	for current := end; current != start; {
		previous := parents[current]
		flow[previous][current]--
		reversed = append(reversed, previous)
		current = previous
	}

	path := make([]string, len(reversed))
	for index := range reversed {
		path[len(reversed)-1-index] = reversed[index]
	}
	return path
}

func cleanFlowPath(network *flowNetwork, rawPath []string) []string {
	path := make([]string, 0, len(rawPath))
	for _, node := range rawPath {
		station := network.station[node]
		if len(path) == 0 || path[len(path)-1] != station {
			path = append(path, station)
		}
	}
	return path
}

func clonePaths(paths [][]string) [][]string {
	result := make([][]string, len(paths))
	for index := range paths {
		result[index] = append([]string(nil), paths[index]...)
	}
	return result
}

func inNode(station string) string {
	return station + "_in"
}

func outNode(station string) string {
	return station + "_out"
}

func flowFromNode(station, start, end string) string {
	switch station {
	case start:
		return start
	case end:
		return inNode(end)
	default:
		return outNode(station)
	}
}

func flowToNode(station, start, end string) string {
	switch station {
	case end:
		return end
	case start:
		return outNode(start)
	default:
		return inNode(station)
	}
}
