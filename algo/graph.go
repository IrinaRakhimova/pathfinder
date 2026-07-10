package algo

// Graph holds our network topology using an Adjacency List.
// The map key is the station name, and the value is a slice of its neighbors.
type Graph struct {
	AdjacencyList map[string][]string
}

// NewGraph initializes and returns an empty Graph instance.
func NewGraph() *Graph {
	return &Graph{
		AdjacencyList: make(map[string][]string),
	}
}

// AddConnection adds a bidirectional (two-way) edge between two stations.
// In this train network, tracks can be traversed in either direction.
func (g *Graph) AddConnection(nodeA, nodeB string) {
	g.AdjacencyList[nodeA] = append(g.AdjacencyList[nodeA], nodeB)
	g.AdjacencyList[nodeB] = append(g.AdjacencyList[nodeB], nodeA)
}

// FindShortestPath executes a Breadth-First Search (BFS) to find the shortest
// available path from start to end. It bypasses any stations marked as blocked.
func (g *Graph) FindShortestPath(start, end string, blockedStations map[string]bool) []string {
	// Queue stores the paths we are currently exploring (FIFO - First In, First Out)
	queue := [][]string{{start}}
	
	// Track visited stations for this specific BFS execution to prevent infinite loops
	visited := make(map[string]bool)
	visited[start] = true

	for len(queue) > 0 {
		// Pop the first path from the front of the queue
		currentPath := queue[0]
		queue = queue[1:]

		// Grab the last station in our current path tracking
		currentStation := currentPath[len(currentPath)-1]

		// Target Acquired: Return the path immediately (BFS guarantees it's the shortest)
		if currentStation == end {
			return currentPath
		}

		// Look through all neighboring tracks
		for _, neighbor := range g.AdjacencyList[currentStation] {
			// A neighbor is viable only if it hasn't been visited yet 
			// AND isn't currently occupied/blocked by another path
			if !visited[neighbor] && !blockedStations[neighbor] {
				visited[neighbor] = true
				
				// Allocate a brand-new slice to prevent memory pollution/overwrites
				newPath := append([]string{}, currentPath...)
				newPath = append(newPath, neighbor)
				
				// Push the extended path to the back of the queue
				queue = append(queue, newPath)
			}
		}
	}
	
	// Return nil if no valid path exists between the stations
	return nil
}

// FindAllPaths runs FindShortestPath iteratively. Every time a path is discovered,
// its intermediate stations are blocked, forcing subsequent passes to find 
// completely alternative, vertex-disjoint routes.
func FindAllPaths(g *Graph, start, end string) [][]string {
	var masterPaths [][]string
	
	// Tracks stations claimed by already-allocated train routes
	blockedStations := make(map[string]bool)

	for {
		// Run BFS to find the next shortest non-blocked option
		path := g.FindShortestPath(start, end, blockedStations)
		
		// Break the loop when BFS can no longer find any connection
		if path == nil {
			break
		}

		// Save the valid path
		masterPaths = append(masterPaths, path)

		// Block intermediate stations of the found path.
		// Start and end stations are skipped because they have infinite capacity.
		for i := 1; i < len(path)-1; i++ {
			blockedStations[path[i]] = true
		}
	}

	return masterPaths
}