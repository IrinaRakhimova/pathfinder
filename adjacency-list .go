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
	for _, line := range lines {

		trimmedLine := strings.TrimSpace(line)

		if trimmedLine == "stations:" {
			isStationsSection = true
			continue
		}

		if trimmedLine == "connections:" {
			isStationsSection = false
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
				Name: name,
				X:    x,
				Y:    y,
			}

			graph.Stations[station.Name] = station
			fmt.Printf("Key: %s -> Value: %+v\n", name, *station)
		}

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
