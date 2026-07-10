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
	// We parse Command Line Arguments
	input, err := ParseArgs()
	if err != nil {
		return err
	}

	// Then we read the raw text file
	lines, err := ParseFile(input.NetworkMapPath)
	if err != nil {
		return err
	}

	// Now we build our graph using the raw lines
	graph := BuildGraph(lines)

	// Run our pathfinding algorithm!
	paths := FindAllPaths(graph, input.StartStation, input.EndStation)

	// And temporary check to verify paths are being found correctly
	if len(paths) == 0 {
		return fmt.Errorf("no path between the start and end stations")
	}

	fmt.Printf("\n--- Path Verification ---\n")
	for i, path := range paths {
		fmt.Printf("Path %d: %v\n", i+1, path)
	}
	fmt.Printf("Total independent paths found: %d\n", len(paths))
	fmt.Printf("Number of trains to distribute: %d\n\n", input.NumTrains)

	// Next part is to distribute the trains
	// down these paths and handle the turn-by-turn simulation printing.

	return nil
}
