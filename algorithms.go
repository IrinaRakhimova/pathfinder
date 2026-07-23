package main

import (
	"fmt"
)

// Algorithm time bros

// getEdgeKey creates a unique, directional-neutral identifier for a track.
func getEdgeKey(nodeA, nodeB string) string {
	if nodeA < nodeB {
		return nodeA + "-" + nodeB
	}
	return nodeB + "-" + nodeA
}

// FindShortestPath executes a BFS using the NetworkGraph structure.
func FindShortestPath(g *NetworkGraph, start, end string, blockedStations map[string]bool, blockedEdges map[string]bool) []string {
	queue := [][]string{{start}}
	visited := make(map[string]bool)
	visited[start] = true

	for len(queue) > 0 {
		currentPath := queue[0]
		queue = queue[1:]
		currentStationName := currentPath[len(currentPath)-1]

		if currentStationName == end {
			return currentPath
		}

		stationStruct := g.Stations[currentStationName]
		if stationStruct == nil {
			continue
		}

		for _, neighbor := range stationStruct.Neighbors {
			neighborName := neighbor.Name
			edgeKey := getEdgeKey(currentStationName, neighborName)

			if !visited[neighborName] && !blockedStations[neighborName] && !blockedEdges[edgeKey] {
				visited[neighborName] = true
				newPath := append([]string{}, currentPath...)
				newPath = append(newPath, neighborName)
				queue = append(queue, newPath)
			}
		}
	}
	return nil
}

// FindAllPaths coordinates the path generation using the custom graph.
func FindAllPaths(g *NetworkGraph, start, end string) [][]string {
	var masterPaths [][]string
	blockedStations := make(map[string]bool)
	blockedEdges := make(map[string]bool)
	seenPaths := make(map[string]bool)

	for {
		path := FindShortestPath(g, start, end, blockedStations, blockedEdges)
		if path == nil {
			break
		}

		pathKey := fmt.Sprintf("%v", path)
		if seenPaths[pathKey] {
			break
		}
		seenPaths[pathKey] = true

		masterPaths = append(masterPaths, path)

		// Block intermediate stations
		for i := 1; i < len(path)-1; i++ {
			blockedStations[path[i]] = true
		}

		// Block tracks used
		for i := 0; i < len(path)-1; i++ {
			edgeKey := getEdgeKey(path[i], path[i+1])
			blockedEdges[edgeKey] = true
		}
	}
	return masterPaths
}
