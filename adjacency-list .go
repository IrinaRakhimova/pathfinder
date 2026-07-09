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

		trimmedLine := strings.TrimSpace(line)

		if trimmedLine == "stations:" {
			isStationsSection = true
			isConnectionsSection = false
			continue
		}

		if trimmedLine == "connections:" {
			isStationsSection = false
			isConnectionsSection = true
			continue
		}

		if isStationsSection == true {
			if strings.Contains(line, "# ") {
				cleanedLines, _, found := strings.Cut(line, "# ")
				if !found {
					continue
				}

				line = cleanedLines
			}

			line = strings.ReplaceAll(line, " ", "")

			lineSplit := strings.Split(line, ",")

			if len(lineSplit) < 3 {
				continue
			}

			name := lineSplit[0]
			err := ValidateStationName(name)
			if err != nil {
				return err
			}

			x, err := strconv.Atoi(lineSplit[1])
			if err != nil {
				return nil, fmt.Errorf("invalid x coordinate")
			}
			y, err := strconv.Atoi(lineSplit[2])
			if err != nil {
				return nil, fmt.Errorf("invalid y coordinate")
			}

			station := &Station{
				Name:      name,
				X:         x,
				Y:         y,
				Neighbors: make([]*Station, 0),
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
				return nil, fmt.Errorf("Error: Connection references a station that doesn't exist")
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
