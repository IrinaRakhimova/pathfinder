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

func run() error {
	input, err := parseCommandLine()
	if err != nil {
		return err
	}

	lines, err := readMapFile(input.NetworkMapPath)
	if err != nil {
		return err
	}

	graph, err := parseNetwork(lines)
	if err != nil {
		return err
	}

	if err := validateRequest(graph, input); err != nil {
		return err
	}

	paths := findBestPaths(graph, input.StartStation, input.EndStation, input.NumTrains)
	if len(paths) == 0 {
		return fmt.Errorf("no path between the start and end stations")
	}

	return simulateAndPrint(
		paths,
		input.NumTrains,
		input.StartStation,
		input.EndStation,
		graph,
		input.Visualize,
		os.Stdout,
	)
}

func validateRequest(graph *NetworkGraph, input *Input) error {
	if input.StartStation == input.EndStation {
		return fmt.Errorf("start and end station are the same")
	}
	if graph.Stations[input.StartStation] == nil {
		return fmt.Errorf("start station %q does not exist", input.StartStation)
	}
	if graph.Stations[input.EndStation] == nil {
		return fmt.Errorf("end station %q does not exist", input.EndStation)
	}
	return nil
}