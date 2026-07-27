package main

import (
	"flag"
	"fmt"
	"strconv"
)

type Input struct {
	NetworkMapPath string
	StartStation   string
	EndStation     string
	NumTrains      int
}

func ParseArgs() (*Input, error) {
	flag.Parse()
	args := flag.Args()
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
	// Protect against OOM crashes on absurd train values
	if numTrains > 10000000 {
		return nil, fmt.Errorf("number of trains exceeds maximum allowed simulation limit")
	}

	return &Input{
		NetworkMapPath: args[0],
		StartStation:   args[1],
		EndStation:     args[2],
		NumTrains:      numTrains,
	}, nil
}
