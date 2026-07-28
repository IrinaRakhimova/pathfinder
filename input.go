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
}

func parseCommandLine() (*Input, error) {
	return parseArgs(os.Args[1:])
}

func parseArgs(args []string) (*Input, error) {
	if len(args) != 4 {
		return nil, fmt.Errorf("expected 4 arguments\nUsage: go run . [path to file containing network map] [start station] [end station] [number of trains]")
	}

	numTrains, err := strconv.Atoi(args[3])
	if err != nil {
		return nil, fmt.Errorf("invalid number of trains")
	}
	if numTrains <= 0 {
		return nil, fmt.Errorf("number of trains must be positive")
	}
	if numTrains > maxTrains {
		return nil, fmt.Errorf("number of trains exceeds maximum allowed simulation limit")
	}

	return &Input{
		NetworkMapPath: args[0],
		StartStation:   args[1],
		EndStation:     args[2],
		NumTrains:      numTrains,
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
