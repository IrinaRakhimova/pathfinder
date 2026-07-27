package main

type FlowEdge struct {
	To       string
	Reverse  int
	Capacity int
	Cost     int
}

type FlowGraph map[string][]FlowEdge

type TrackReference struct {
	FromStation string
	ToStation   string
	FromNode    string
	EdgeIndex   int
}

type FlowNetwork struct {
	Graph     FlowGraph
	Source    string
	Sink      string
	TrackRefs []TrackReference
}

func addFlowEdge(
	graph FlowGraph,
	from string,
	to string,
	capacity int,
	cost int,
) int {
	forwardIndex := len(graph[from])
	reverseIndex := len(graph[to])

	forward := FlowEdge{
		To:       to,
		Reverse:  reverseIndex,
		Capacity: capacity,
		Cost:     cost,
	}

	reverse := FlowEdge{
		To:       from,
		Reverse:  forwardIndex,
		Capacity: 0,
		Cost:     -cost,
	}

	graph[from] = append(graph[from], forward)
	graph[to] = append(graph[to], reverse)

	return forwardIndex
}

func inNode(station string) string {
	return station + "_in"
}

func outNode(station string) string {
	return station + "_out"
}

func buildFlowNetwork(
	network *NetworkGraph,
	start string,
	end string,
	numTrains int,
) FlowNetwork {
	graph := make(FlowGraph)

	for stationName := range network.Stations {
		capacity := 1

		if stationName == start || stationName == end {
			capacity = numTrains
		}

		addFlowEdge(
			graph,
			inNode(stationName),
			outNode(stationName),
			capacity,
			0,
		)
	}

	var trackRefs []TrackReference

	for fromName, station := range network.Stations {
		for _, neighbor := range station.Neighbors {
			toName := neighbor.Name

			from := outNode(fromName)
			to := inNode(toName)

			edgeIndex := addFlowEdge(
				graph,
				from,
				to,
				1,
				1,
			)

			trackRefs = append(trackRefs, TrackReference{
				FromStation: fromName,
				ToStation:   toName,
				FromNode:    from,
				EdgeIndex:   edgeIndex,
			})
		}
	}

	return FlowNetwork{
		Graph:     graph,
		Source:    outNode(start),
		Sink:      inNode(end),
		TrackRefs: trackRefs,
	}
}

func augmentFlow(
	graph FlowGraph,
	source string,
	sink string,
	previousNode map[string]string,
	previousEdge map[string]int,
) {
	for current := sink; current != source; {
		from := previousNode[current]
		edgeIndex := previousEdge[current]

		edge := graph[from][edgeIndex]
		to := edge.To
		reverseIndex := edge.Reverse

		graph[from][edgeIndex].Capacity--

		graph[to][reverseIndex].Capacity++

		current = from
	}
}

func edgeCarriesFlow(
	graph FlowGraph,
	fromNode string,
	edgeIndex int,
) bool {
	edge := graph[fromNode][edgeIndex]
	reverseEdge := graph[edge.To][edge.Reverse]

	return reverseEdge.Capacity > 0
}