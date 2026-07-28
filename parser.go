package main

import (
	"fmt"
	"strconv"
	"strings"
)

type mapSection uint8

const (
	noSection mapSection = iota
	stationsSection
	connectionsSection
)

func parseNetwork(lines []string) (*NetworkGraph, error) {
	graph := newNetworkGraph()
	usedCoordinates := make(map[[2]int]string)
	section := noSection
	foundStations := false
	foundConnections := false

	for _, rawLine := range lines {
		line := cleanMapLine(rawLine)
		if line == "" {
			continue
		}

		switch line {
		case "stations:":
			section = stationsSection
			foundStations = true
			continue
		case "connections:":
			section = connectionsSection
			foundConnections = true
			continue
		}

		if !foundStations {
			return nil, fmt.Errorf("map does not contain a 'stations:' section")
		}

		var err error
		switch section {
		case stationsSection:
			err = parseStationLine(graph, usedCoordinates, line)
		case connectionsSection:
			err = parseConnectionLine(graph, line)
		default:
			err = fmt.Errorf("data appears outside a map section: %q", line)
		}
		if err != nil {
			return nil, err
		}
	}

	if !foundConnections {
		return nil, fmt.Errorf("map does not contain a 'connections:' section")
	}
	return graph, nil
}

func parseStationLine(graph *NetworkGraph, usedCoordinates map[[2]int]string, line string) error {
	parts := strings.Split(removeHorizontalWhitespace(line), ",")
	if len(parts) != 3 {
		return fmt.Errorf("invalid station format: %q", line)
	}

	name := parts[0]
	if err := validateStationName(name); err != nil {
		return err
	}

	x, err := parseCoordinate("x", parts[1])
	if err != nil {
		return err
	}
	y, err := parseCoordinate("y", parts[2])
	if err != nil {
		return err
	}

	coordinate := [2]int{x, y}
	if station, exists := usedCoordinates[coordinate]; exists {
		return fmt.Errorf(
			"stations %q and %q have the same coordinates (%d,%d)",
			station,
			name,
			x,
			y,
		)
	}

	if err := graph.addStation(name, x, y); err != nil {
		return err
	}
	usedCoordinates[coordinate] = name
	return nil
}

func parseConnectionLine(graph *NetworkGraph, line string) error {
	line = removeHorizontalWhitespace(line)
	if strings.Count(line, "-") != 1 {
		return fmt.Errorf("invalid connection: %q", line)
	}

	from, to, found := strings.Cut(line, "-")
	if !found || from == "" || to == "" {
		return fmt.Errorf("invalid connection: %q", line)
	}
	return graph.addConnection(from, to)
}

func cleanMapLine(line string) string {
	if comment := strings.IndexByte(line, '#'); comment >= 0 {
		line = line[:comment]
	}
	return strings.TrimSpace(line)
}

func removeHorizontalWhitespace(value string) string {
	return strings.Map(func(r rune) rune {
		if r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, value)
}

func parseCoordinate(axis, value string) (int, error) {
	coordinate, err := strconv.Atoi(value)
	if err != nil || coordinate < 0 {
		return 0, fmt.Errorf("%s coordinate must be a non-negative integer", axis)
	}
	return coordinate, nil
}

func validateStationName(name string) error {
	if name == "" {
		return fmt.Errorf("station name cannot be empty")
	}
	for _, character := range name {
		valid := character >= 'a' && character <= 'z' ||
			character >= '0' && character <= '9' ||
			character == '_'
		if !valid {
			return fmt.Errorf("invalid station name: %q", name)
		}
	}
	return nil
}
