package main

import (
	"math"
	"sort"
)

// getEdgeKey creates a unique, direction-neutral identifier for a track.
func getEdgeKey(nodeA, nodeB string) string {
	if nodeA < nodeB {
		return nodeA + "-" + nodeB
	}
	return nodeB + "-" + nodeA
}

type flowEdge struct {
	to   int
	rev  int
	cap  int
	cost int
}

type flowGraph [][]flowEdge

type edgeRef struct {
	from  int
	index int
}

type trackFlowRefs struct {
	a, b  string
	fromA edgeRef
	fromB edgeRef
	toA   edgeRef
	toB   edgeRef
}

func (g *flowGraph) addEdge(from, to, capacity, cost int) edgeRef {
	forwardIndex := len((*g)[from])
	reverseIndex := len((*g)[to])

	(*g)[from] = append((*g)[from], flowEdge{
		to:   to,
		rev:  reverseIndex,
		cap:  capacity,
		cost: cost,
	})
	(*g)[to] = append((*g)[to], flowEdge{
		to:   from,
		rev:  forwardIndex,
		cap:  0,
		cost: -cost,
	})

	return edgeRef{from: from, index: forwardIndex}
}

func (g flowGraph) edgeUsed(ref edgeRef) bool {
	edge := g[ref.from][ref.index]
	return g[edge.to][edge.rev].cap > 0
}

// addShortestFlowPath adds one shortest path to the current residual flow.
// Reverse residual edges allow an earlier path to be rearranged instead of
// permanently blocking the stations it happened to choose.
func (g *flowGraph) addShortestFlowPath(source, sink int) bool {
	const unreachable = math.MaxInt / 4

	distance := make([]int, len(*g))
	previousNode := make([]int, len(*g))
	previousEdge := make([]int, len(*g))
	inQueue := make([]bool, len(*g))

	for i := range distance {
		distance[i] = unreachable
		previousNode[i] = -1
	}

	distance[source] = 0
	queue := []int{source}
	inQueue[source] = true

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		inQueue[node] = false

		for edgeIndex, edge := range (*g)[node] {
			if edge.cap == 0 || distance[node]+edge.cost >= distance[edge.to] {
				continue
			}

			distance[edge.to] = distance[node] + edge.cost
			previousNode[edge.to] = node
			previousEdge[edge.to] = edgeIndex

			if !inQueue[edge.to] {
				queue = append(queue, edge.to)
				inQueue[edge.to] = true
			}
		}
	}

	if previousNode[sink] == -1 {
		return false
	}

	for node := sink; node != source; node = previousNode[node] {
		from := previousNode[node]
		edgeIndex := previousEdge[node]
		reverseIndex := (*g)[from][edgeIndex].rev

		(*g)[from][edgeIndex].cap--
		(*g)[node][reverseIndex].cap++
	}

	return true
}

// extractFlowPaths converts the current integral flow back into station paths.
func extractFlowPaths(g flowGraph, tracks []trackFlowRefs, start, end string) [][]string {
	nextStations := make(map[string][]string)

	for _, track := range tracks {
		fromA := g.edgeUsed(track.fromA)
		fromB := g.edgeUsed(track.fromB)
		toA := g.edgeUsed(track.toA)
		toB := g.edgeUsed(track.toB)

		switch {
		case fromA && toB:
			nextStations[track.a] = append(nextStations[track.a], track.b)
		case fromB && toA:
			nextStations[track.b] = append(nextStations[track.b], track.a)
		}
	}

	for station := range nextStations {
		sort.Strings(nextStations[station])
	}

	var paths [][]string
	for len(nextStations[start]) > 0 {
		current := start
		path := []string{start}

		for current != end {
			destinations := nextStations[current]
			if len(destinations) == 0 {
				return nil
			}

			next := destinations[0]
			nextStations[current] = destinations[1:]
			path = append(path, next)
			current = next

			if len(path) > len(nextStations)+2 {
				return nil
			}
		}

		paths = append(paths, path)
	}

	return paths
}

func copyPaths(paths [][]string) [][]string {
	result := make([][]string, len(paths))
	for i := range paths {
		result[i] = append([]string(nil), paths[i]...)
	}
	return result
}

// calculateTurns returns the completion turn of the last train when trains are
// assigned to whichever path currently gives the earliest arrival.
func calculateTurns(paths [][]string, numTrains int) int {
	trainsOnPath := make([]int, len(paths))

	for train := 0; train < numTrains; train++ {
		bestPath := 0
		bestFinish := len(paths[0]) - 1 + trainsOnPath[0]

		for pathIndex := 1; pathIndex < len(paths); pathIndex++ {
			finish := len(paths[pathIndex]) - 1 + trainsOnPath[pathIndex]
			if finish < bestFinish {
				bestPath = pathIndex
				bestFinish = finish
			}
		}

		trainsOnPath[bestPath]++
	}

	turns := 0
	for pathIndex, trainCount := range trainsOnPath {
		if trainCount == 0 {
			continue
		}

		pathTurns := len(paths[pathIndex]) - 1 + trainCount - 1
		if pathTurns > turns {
			turns = pathTurns
		}
	}

	return turns
}

// FindAllPaths finds compatible paths and keeps the path count that moves the
// requested number of trains in the fewest turns.
func FindAllPaths(g *NetworkGraph, start, end string, numTrains int) [][]string {
	stationNames := make([]string, 0, len(g.Stations))
	for name := range g.Stations {
		stationNames = append(stationNames, name)
	}
	sort.Strings(stationNames)

	// Every station has an "in" and "out" node. Intermediate stations have
	// capacity one; start and end can hold all trains.
	inNode := make(map[string]int, len(stationNames))
	outNode := make(map[string]int, len(stationNames))
	nodeCount := 0
	for _, name := range stationNames {
		inNode[name] = nodeCount
		nodeCount++
		outNode[name] = nodeCount
		nodeCount++
	}

	type track struct{ a, b string }
	var tracks []track
	for _, name := range stationNames {
		for _, neighbor := range g.Stations[name].Neighbors {
			if name < neighbor.Name {
				tracks = append(tracks, track{name, neighbor.Name})
			}
		}
	}

	// A track gadget gives an undirected physical track one shared unit of
	// capacity, regardless of which direction a path uses it.
	trackNodesStart := nodeCount
	nodeCount += len(tracks) * 2
	network := make(flowGraph, nodeCount)

	for _, name := range stationNames {
		capacity := 1
		if name == start || name == end {
			capacity = numTrains
		}
		network.addEdge(inNode[name], outNode[name], capacity, 0)
	}

	trackRefs := make([]trackFlowRefs, 0, len(tracks))
	for i, track := range tracks {
		trackIn := trackNodesStart + i*2
		trackOut := trackIn + 1

		fromA := network.addEdge(outNode[track.a], trackIn, 1, 0)
		fromB := network.addEdge(outNode[track.b], trackIn, 1, 0)
		network.addEdge(trackIn, trackOut, 1, 1)
		toA := network.addEdge(trackOut, inNode[track.a], 1, 0)
		toB := network.addEdge(trackOut, inNode[track.b], 1, 0)

		trackRefs = append(trackRefs, trackFlowRefs{
			a: track.a, b: track.b,
			fromA: fromA, fromB: fromB,
			toA: toA, toB: toB,
		})
	}

	source := outNode[start]
	sink := inNode[end]
	bestTurns := math.MaxInt
	var bestPaths [][]string

	for pathCount := 1; pathCount <= numTrains; pathCount++ {
		if !network.addShortestFlowPath(source, sink) {
			break
		}

		paths := extractFlowPaths(network, trackRefs, start, end)
		if len(paths) != pathCount {
			continue
		}

		turns := calculateTurns(paths, numTrains)
		if turns < bestTurns {
			bestTurns = turns
			bestPaths = copyPaths(paths)
		}
	}

	return bestPaths
}
