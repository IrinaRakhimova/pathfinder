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

		line := strings.TrimSpace(line)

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
