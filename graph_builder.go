package main

import (
	"strings"
)

// BuildGraph processes raw map lines, filters out comments, and populates the graph
func BuildGraph(lines []string) *Graph {
	g := NewGraph()
	inConnectionsSection := false

	for _, line := range lines {
		// 1. Strip comments out completely
		if idx := strings.Index(line, "#"); idx != -1 {
			line = line[:idx]
		}

		// 2. Clean up surrounding whitespace
		line = strings.TrimSpace(line)

		// Skip empty lines
		if line == "" {
			continue
		}

		// 3. Track sections
		if line == "stations:" {
			inConnectionsSection = false
			continue
		}
		if line == "connections:" {
			inConnectionsSection = true
			continue
		}

		// 4. If we are in the connections block, parse and add edges
		if inConnectionsSection {
			parts := strings.Split(line, "-")
			if len(parts) == 2 {
				stationA := strings.TrimSpace(parts[0])
				stationB := strings.TrimSpace(parts[1])
				g.AddConnection(stationA, stationB)
			}
		}
	}

	return g
}
