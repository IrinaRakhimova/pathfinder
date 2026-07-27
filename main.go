package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// Our Step by step so we know what we are doing in order

func run() error {
	// 1. Parsing Command Line Arguments
	input, err := ParseArgs()
	if err != nil {
		return err
	}

	// 2. Reading the Map File
	lines, err := ParseFile(input.NetworkMapPath)
	if err != nil {
		return err
	}

	// 3. Building Network Graph Topology
	stationsMap, err := createAdjacencyList(lines)
	if err != nil {
		return err
	}

	// 4. Input Validations
	if input.StartStation == input.EndStation {
		return fmt.Errorf("start and end station are the same")
	}
	if _, exists := stationsMap.Stations[input.StartStation]; !exists {
		return fmt.Errorf("start station %q does not exist", input.StartStation)
	}
	if _, exists := stationsMap.Stations[input.EndStation]; !exists {
		return fmt.Errorf("end station %q does not exist", input.EndStation)
	}

	// 5. Find the best compatible path set.
paths := FindBestPaths(
	stationsMap,
	input.StartStation,
	input.EndStation,
	input.NumTrains,
)

if len(paths) == 0 {
	return fmt.Errorf(
		"no path between the start and end stations",
	)
}

// 6. Distribute and simulate trains.
trains := DistributeTrains(
	paths,
	input.NumTrains,
)

SimulateAndPrint(
	trains,
	input.EndStation,
)

return nil
}
