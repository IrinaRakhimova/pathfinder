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
	isStationsSection := false
	isConnectionsSection := false

	for _, line := range lines {

		if line == "" {
			continue
		}

		line = strings.TrimSpace(line)

		if line == "stations:" {
			isStationsSection = true
			isConnectionsSection = false
			continue
		}

		if line == "connections:" {
			isStationsSection = false
			isConnectionsSection = true
			continue
		}

		if isStationsSection == true {
			if idx := strings.IndexByte(line, '#'); idx != -1 {
				line = strings.TrimSpace(line[:idx])
			}

			line = strings.ReplaceAll(line, " ", "")

			lineSplit := strings.Split(line, ",")

			if len(lineSplit) < 3 {
				continue
			}

			name := lineSplit[0]
			err := ValidateStationName(name)
			if err != nil {
				return nil, err
			}

			x, err := strconv.Atoi(lineSplit[1])
			if err != nil {
				return nil, fmt.Errorf("invalid x coordinate")
			}
			if x <= 0 {
				return nil, fmt.Errorf("x coordinate must be positive")
			}
			y, err := strconv.Atoi(lineSplit[2])
			if err != nil {
				return nil, fmt.Errorf("invalid y coordinate")
			}
			if y <= 0 {
				return nil, fmt.Errorf("y coordinate must be positive")
			}

			station := &Station{
				Name:      name,
				X:         x,
				Y:         y,
				Neighbors: make([]*Station, 0),
			}
			// check before writing to map if key already exists
			if _, exists := graph.Stations[name]; exists {
				return nil, fmt.Errorf("duplicate station name: %q", name)
			}
			graph.Stations[station.Name] = station

		}

		if isConnectionsSection == true {
			line = strings.ReplaceAll(line, " ", "")

			station, neighbor, found := strings.Cut(line, "-")

			if !found {
				continue
			}

			stationName, existStation := graph.Stations[station]
			neighborName, existNeighbor := graph.Stations[neighbor]

			if !existStation || !existNeighbor {
				return nil, fmt.Errorf("connection references a station that doesn't exist")
			}

			if hasNeighbor(stationName, neighborName) {
				return nil, fmt.Errorf("duplicate connection: %s-%s", station, neighbor)
			}

			stationName.Neighbors = append(stationName.Neighbors, neighborName)
			neighborName.Neighbors = append(neighborName.Neighbors, stationName)
		}

	}

	//Prints the map to test
	for name, station := range graph.Stations {
		fmt.Printf("Station: %s (X: %d, Y: %d)\n", name, station.X, station.Y)
		fmt.Print("  ↳ Connections: ")

		if len(station.Neighbors) == 0 {
			fmt.Println("None")
			continue
		}

		var neighborNames []string
		for _, neighbor := range station.Neighbors {
			neighborNames = append(neighborNames, neighbor.Name)
		}

		fmt.Println(strings.Join(neighborNames, ", "))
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
