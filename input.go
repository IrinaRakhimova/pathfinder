package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const maxTrains = 10000000

type Input struct {
	NetworkMapPath string
	StartStation   string
	EndStation     string
	NumTrains      int
	Visualize      bool // Flag for bonus interactive color grid
}

func parseCommandLine() (*Input, error) {
	return parseArgs(os.Args[1:])
}

func parseArgs(args []string) (*Input, error) {
	visualize := false
	filteredArgs := make([]string, 0, len(args))

	// Extract visualize flag if present
	for _, arg := range args {
		if arg == "-v" || arg == "--visualize" {
			visualize = true
		} else {
			filteredArgs = append(filteredArgs, arg)
		}
	}

	if len(filteredArgs) != 4 {
		return nil, fmt.Errorf("expected 4 arguments\nUsage: go run . [-v] [map file] [start] [end] [number of trains]")
	}

	numTrains, err := strconv.Atoi(filteredArgs[3])
	if err != nil {
		return nil, fmt.Errorf("invalid number of trains")
	}
	if numTrains <= 0 {
		return nil, fmt.Errorf("negative number of trains? Are we drunk? What do you think about a -2000€ raise in your salary? Sounds bad right? So get a grip fool!")
	}
	if numTrains > maxTrains {
		return nil, fmt.Errorf("You're using more trains than your allowed to, tell your people they will have to wait")
	}

	return &Input{
		NetworkMapPath: filteredArgs[0],
		StartStation:   filteredArgs[1],
		EndStation:     filteredArgs[2],
		NumTrains:      numTrains,
		Visualize:      visualize,
	}, nil
}

func readMapFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open network map")
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	if scanner.Err() != nil {
		return nil, fmt.Errorf("error reading network map file")
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("network map file is empty")
	}
	return lines, nil
}