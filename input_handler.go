package main

import (
	"flag"
	"fmt"
	"os"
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
	// check if there are 4 args
	args := flag.Args()
	if len(args) != 4 {
		return nil, fmt.Errorf("expected 4 arguments\nUsage: go run . [path to file containing network map] [start station] [end station] [number of trains]")
	}
	// check file
	path := args[0]
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open network map")
	}
	defer file.Close()
	// check num of trains
	numTrains, err := strconv.Atoi(args[3])
	if err != nil {
		return nil, fmt.Errorf("invalid number of trains")
	}
	if numTrains <= 0 {
		return nil, fmt.Errorf("number of trains must be positive")
	}

	return &Input{
		NetworkMapPath: path,
		StartStation:   args[1],
		EndStation:     args[2],
		NumTrains:      numTrains,
	}, nil
}

/*Your pathfinder will need to handle the following errors:

-Incorrect number of command line arguments
Start station does not exist
End station does not exist
Start and end station are the same
No path between the start and end stations
Duplicate connections, including those which are described in reverse
-Number of trains is not a valid positive integer
Any coordinates which are not a valid positive integer
Two stations exist at the exact same coordinate location
Any connection with a stations which does not exist
Duplicate station names
Invalid station names */
