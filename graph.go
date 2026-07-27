package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

type Station struct {
	Name      string
	X, Y      int
	Neighbors []*Station
}

type NetworkGraph struct {
	Stations map[string]*Station
}

func createAdjacencyList(lines []string) (*NetworkGraph, error) {
	graph := &NetworkGraph{
		Stations: make(map[string]*Station),
	}
	usedCoords := make(map[string]bool)

	isStationsSection := false
	isConnectionsSection := false
	hasStationsHeader := false
	hasConnectionsHeader := false

	for _, line := range lines {
		if idx := strings.IndexByte(line, '#'); idx != -1 {
			line = line[:idx]
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if line == "stations:" {
			isStationsSection = true
			isConnectionsSection = false
			hasStationsHeader = true
			continue
		}

		if line == "connections:" {
			isStationsSection = false
			isConnectionsSection = true
			hasConnectionsHeader = true
			continue
		}

		// --- STATIONS SECTION ---
		if isStationsSection {
			// Enforce mandatory 10,000 station limit
			if len(graph.Stations) >= 10000 {
				return nil, fmt.Errorf("network map exceeds maximum limit of 10000 stations")
			}

			lineNoSpace := strings.ReplaceAll(line, " ", "")
			lineSplit := strings.Split(lineNoSpace, ",")

			if len(lineSplit) < 3 {
				return nil, fmt.Errorf("invalid station format")
			}

			name := lineSplit[0]
			if err := ValidateStationName(name); err != nil {
				return nil, err
			}

			x, err := strconv.Atoi(lineSplit[1])
			if err != nil || x <= 0 {
				return nil, fmt.Errorf("x coordinate must be a positive integer")
			}
			y, err := strconv.Atoi(lineSplit[2])
			if err != nil || y <= 0 {
				return nil, fmt.Errorf("y coordinate must be a positive integer")
			}

			if _, exists := graph.Stations[name]; exists {
				return nil, fmt.Errorf("duplicate station name: %q", name)
			}

			coordKey := fmt.Sprintf("%d,%d", x, y)
			if usedCoords[coordKey] {
				return nil, fmt.Errorf("two stations exist at the exact same coordinate location: (%d, %d)", x, y)
			}
			usedCoords[coordKey] = true

			station := &Station{
				Name:      name,
				X:         x,
				Y:         y,
				Neighbors: make([]*Station, 0),
			}
			graph.Stations[name] = station
		}

		// --- CONNECTIONS SECTION ---
		if isConnectionsSection {
			lineNoSpace := strings.ReplaceAll(line, " ", "")
			station, neighbor, found := strings.Cut(lineNoSpace, "-")

			if !found {
				continue
			}

			stationStruct, existStation := graph.Stations[station]
			neighborStruct, existNeighbor := graph.Stations[neighbor]

			if !existStation || !existNeighbor {
				return nil, fmt.Errorf("connection references a station that doesn't exist")
			}

			if hasNeighbor(stationStruct, neighborStruct) {
				return nil, fmt.Errorf("duplicate connection: %s-%s", station, neighbor)
			}

			stationStruct.Neighbors = append(stationStruct.Neighbors, neighborStruct)
			neighborStruct.Neighbors = append(neighborStruct.Neighbors, stationStruct)
		}
	}

	// Validate section headers existence
	if !hasStationsHeader {
		return nil, fmt.Errorf("map does not contain a 'stations:' section")
	}
	if !hasConnectionsHeader {
		return nil, fmt.Errorf("map does not contain a 'connections:' section")
	}

	return graph, nil
}

func ValidateStationName(name string) error {
	for _, r := range name {
		if !unicode.IsLower(r) && !unicode.IsDigit(r) && r != '_' {
			return fmt.Errorf("invalid station name: %q", name)
		}
	}
	return nil
}

func hasNeighbor(station *Station, neighbor *Station) bool {
	for _, n := range station.Neighbors {
		if n == neighbor {
			return true
		}
	}
	return false
}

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

		for i := 1; i < len(path)-1; i++ {
			blockedStations[path[i]] = true
		}

		for i := 0; i < len(path)-1; i++ {
			edgeKey := getEdgeKey(path[i], path[i+1])
			blockedEdges[edgeKey] = true
		}
	}
	return masterPaths
}
