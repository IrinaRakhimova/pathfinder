package algo

// This graph holds our network topology using an Adjacency List.
// The map key is the station name, and the value is a slice of its neighbors.
type Graph struct {
	AdjacencyList map[string][]string
}

// This function NewGraph initializes and returns an empty Graph instance.
func NewGraph() *Graph {
	return &Graph{
		AdjacencyList: make(map[string][]string),
	}
}

// AddConnection adds two-way edge between two stations.
// In this train network, tracks can be traversed in either direction.
func (g *Graph) AddConnection(nodeA, nodeB string) {
	g.AdjacencyList[nodeA] = append(g.AdjacencyList[nodeA], nodeB)
	g.AdjacencyList[nodeB] = append(g.AdjacencyList[nodeB], nodeA)
}

// FindShortestPath executes a Breadth-First Search (BFS - Big F*cking Search) to find the shortest
// available path from start to end. It bypasses any stations marked as blocked.
func (g *Graph) FindShortestPath(start, end string, blockedStations map[string]bool) []string {
	// Queue stores the paths we are currently exploring First In, First Out
	queue := [][]string{{start}}

	// It's important that we track visited stations for this specific
	// B(ig)F(*cking)S(earch) execution to prevent infinite loops
	visited := make(map[string]bool)
	visited[start] = true

	for len(queue) > 0 {
		// We pop the first path from the front of the queue
		currentPath := queue[0]
		queue = queue[1:]

		// Then we grab the last station in our current path tracking
		currentStation := currentPath[len(currentPath)-1]

		// Houston, target Acquired! Now we return the path immediately
		// Our B(ig)F(*cking)S(earch) guarantees it's the shortest
		if currentStation == end {
			return currentPath
		}

		// Now we look through all neighboring tracks
		for _, neighbor := range g.AdjacencyList[currentStation] {
			// A neighbor is viable ONLY if it hasn't been visited yet
			// AND isn't currently occupied/blocked by another path
			if !visited[neighbor] && !blockedStations[neighbor] {
				visited[neighbor] = true

				// We then allocate a brand-new slice to prevent memory pollution/overwrites
				newPath := append([]string{}, currentPath...)
				newPath = append(newPath, neighbor)

				// We push the extended path to the back of the queue
				queue = append(queue, newPath)
			}
		}
	}

	// Return nil if no valid path exists between the stations
	return nil
}

// FindAllPaths runs FindShortestPath iteratively. Every time a path is discovered,
// its intermediate stations are blocked, forcing subsequent passes to find completely new alternatives
func FindAllPaths(g *Graph, start, end string) [][]string {
	var masterPaths [][]string

	// It tracks stations claimed by already allocated train routes
	blockedStations := make(map[string]bool)

	for {
		// It run (ig)F(*cking)S(earch) to find the next shortest non-blocked option
		path := g.FindShortestPath(start, end, blockedStations)

		// Then it breaks the loop when (ig)F(*cking)S(earch) can no longer find any connection
		if path == nil {
			break
		}

		// We save the valid path
		masterPaths = append(masterPaths, path)

		// We block intermediate stations of the found path.
		// The start and end stations are skipped because they have infinite capacity.
		for i := 1; i < len(path)-1; i++ {
			blockedStations[path[i]] = true
		}
	}

	return masterPaths
}
