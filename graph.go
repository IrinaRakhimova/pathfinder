package main

import "fmt"

const maxStations = 10000

type Station struct {
	Name      string
	X, Y      int
	Neighbors []*Station
}

type NetworkGraph struct {
	Stations map[string]*Station
}

func newNetworkGraph() *NetworkGraph {
	return &NetworkGraph{
		Stations: make(map[string]*Station),
	}
}

func (g *NetworkGraph) addStation(name string, x, y int) error {
	if _, exists := g.Stations[name]; exists {
		return fmt.Errorf("duplicate station name: %q", name)
	}
	if len(g.Stations) >= maxStations {
		return fmt.Errorf("network map exceeds maximum limit of %d stations", maxStations)
	}

	g.Stations[name] = &Station{
		Name: name,
		X:    x,
		Y:    y,
	}
	return nil
}

func (g *NetworkGraph) addConnection(fromName, toName string) error {
	from := g.Stations[fromName]
	to := g.Stations[toName]

	if from == nil || to == nil {
		return fmt.Errorf("connection references a station that doesn't exist")
	}
	if from == to {
		return fmt.Errorf("station %q cannot connect to itself", fromName)
	}
	if from.hasNeighbor(to) {
		return fmt.Errorf("duplicate connection: %s-%s", fromName, toName)
	}

	from.Neighbors = append(from.Neighbors, to)
	to.Neighbors = append(to.Neighbors, from)
	return nil
}

func (s *Station) hasNeighbor(target *Station) bool {
	for _, neighbor := range s.Neighbors {
		if neighbor == target {
			return true
		}
	}
	return false
}
