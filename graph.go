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
		// Universal comment stripping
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

// ============================================================================
// OPTIMAL MAX-FLOW PATHFINDING (EDMONDS-KARP + NODE SPLITTING)
// ============================================================================

// getEdgeKey creates a direction-neutral identifier for a track.
func getEdgeKey(nodeA, nodeB string) string {
	if nodeA < nodeB {
		return nodeA + "-" + nodeB
	}
	return nodeB + "-" + nodeA
}

type FlowNetwork struct {
	Capacity map[string]map[string]int
	Flow     map[string]map[string]int
	Adj      map[string][]string
}

func NewFlowNetwork() *FlowNetwork {
	return &FlowNetwork{
		Capacity: make(map[string]map[string]int),
		Flow:     make(map[string]map[string]int),
		Adj:      make(map[string][]string),
	}
}

func (fn *FlowNetwork) AddEdge(u, v string, cap int) {
	if fn.Capacity[u] == nil {
		fn.Capacity[u] = make(map[string]int)
		fn.Flow[u] = make(map[string]int)
	}
	if fn.Capacity[v] == nil {
		fn.Capacity[v] = make(map[string]int)
		fn.Flow[v] = make(map[string]int)
	}
	fn.Capacity[u][v] = cap

	if !contains(fn.Adj[u], v) {
		fn.Adj[u] = append(fn.Adj[u], v)
	}
	if !contains(fn.Adj[v], u) {
		fn.Adj[v] = append(fn.Adj[v], u)
	}
}

func contains(slice []string, val string) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

func BuildNodeSplitNetwork(g *NetworkGraph, start, end string) *FlowNetwork {
	fn := NewFlowNetwork()

	for name := range g.Stations {
		if name == start || name == end {
			continue
		}
		fn.AddEdge(name+"_in", name+"_out", 1)
	}

	for uName, uStation := range g.Stations {
		for _, vStation := range uStation.Neighbors {
			vName := vStation.Name

			fromNode := uName + "_out"
			if uName == start {
				fromNode = start
			} else if uName == end {
				fromNode = end + "_in"
			}

			toNode := vName + "_in"
			if vName == end {
				toNode = end
			} else if vName == start {
				toNode = start + "_out"
			}

			fn.AddEdge(fromNode, toNode, 1)
		}
	}

	return fn
}

func FindAllPaths(g *NetworkGraph, start, end string, numTrains int) [][]string {
	fn := BuildNodeSplitNetwork(g, start, end)

	var candidatePathSets [][][]string

	for {
		parent := make(map[string]string)
		visited := make(map[string]bool)
		queue := []string{start}
		visited[start] = true

		found := false
		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]

			if curr == end {
				found = true
				break
			}

			for _, neighbor := range fn.Adj[curr] {
				residualCap := fn.Capacity[curr][neighbor] - fn.Flow[curr][neighbor]
				if !visited[neighbor] && residualCap > 0 {
					visited[neighbor] = true
					parent[neighbor] = curr
					queue = append(queue, neighbor)
				}
			}
		}

		if !found {
			break
		}

		curr := end
		for curr != start {
			p := parent[curr]
			fn.Flow[p][curr] += 1
			fn.Flow[curr][p] -= 1
			curr = p
		}

		paths := extractPathsFromFlow(fn, start, end)
		if len(paths) > 0 {
			candidatePathSets = append(candidatePathSets, paths)
		}
	}

	if len(candidatePathSets) == 0 {
		return nil
	}

	bestSetIdx := 0
	minTurns := calculateTotalTurns(candidatePathSets[0], numTrains)

	for i := 1; i < len(candidatePathSets); i++ {
		turns := calculateTotalTurns(candidatePathSets[i], numTrains)
		if turns < minTurns {
			minTurns = turns
			bestSetIdx = i
		}
	}

	return candidatePathSets[bestSetIdx]
}

func extractPathsFromFlow(fn *FlowNetwork, start, end string) [][]string {
	flowCopy := make(map[string]map[string]int)
	for u, neighbors := range fn.Flow {
		flowCopy[u] = make(map[string]int)
		for v, f := range neighbors {
			if f > 0 {
				flowCopy[u][v] = f
			}
		}
	}

	var extractedPaths [][]string

	for {
		queue := []string{start}
		parent := make(map[string]string)
		visited := make(map[string]bool)
		visited[start] = true

		found := false
		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]

			if curr == end {
				found = true
				break
			}

			for v, f := range flowCopy[curr] {
				if f > 0 && !visited[v] {
					visited[v] = true
					parent[v] = curr
					queue = append(queue, v)
				}
			}
		}

		if !found {
			break
		}

		var rawPath []string
		curr := end
		for curr != start {
			rawPath = append([]string{curr}, rawPath...)
			p := parent[curr]
			flowCopy[p][curr] -= 1
			curr = p
		}
		rawPath = append([]string{start}, rawPath...)

		var cleanPath []string
		for _, node := range rawPath {
			stationName := strings.TrimSuffix(strings.TrimSuffix(node, "_in"), "_out")
			if len(cleanPath) == 0 || cleanPath[len(cleanPath)-1] != stationName {
				cleanPath = append(cleanPath, stationName)
			}
		}

		extractedPaths = append(extractedPaths, cleanPath)
	}

	return extractedPaths
}

func calculateTotalTurns(paths [][]string, numTrains int) int {
	trainsOnPath := make([]int, len(paths))

	for i := 0; i < numTrains; i++ {
		bestIdx := 0
		bestScore := (len(paths[0]) - 1) + trainsOnPath[0]

		for p := 1; p < len(paths); p++ {
			score := (len(paths[p]) - 1) + trainsOnPath[p]
			if score < bestScore {
				bestScore = score
				bestIdx = p
			}
		}
		trainsOnPath[bestIdx]++
	}

	maxTurns := 0
	for p := 0; p < len(paths); p++ {
		if trainsOnPath[p] > 0 {
			turns := (len(paths[p]) - 1) + trainsOnPath[p] - 1
			if turns > maxTurns {
				maxTurns = turns
			}
		}
	}

	return maxTurns
}
