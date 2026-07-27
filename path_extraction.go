package main

import "sort"

func extractPaths(
	network FlowNetwork,
	start string,
	end string,
) [][]string {
	nextStations := make(map[string][]string)

	for _, reference := range network.TrackRefs {
		if !edgeCarriesFlow(
			network.Graph,
			reference.FromNode,
			reference.EdgeIndex,
		) {
			continue
		}

		nextStations[reference.FromStation] = append(
			nextStations[reference.FromStation],
			reference.ToStation,
		)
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

			if len(path) > len(network.Graph) {
				return nil
			}
		}

		paths = append(paths, path)
	}

	return paths
}