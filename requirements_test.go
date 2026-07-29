package main

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func TestMandatoryBenchmarks(t *testing.T) {
	tests := []struct {
		name, network, start, end string
		trains, maxTurns          int
	}{
		{"bond square", bondSquareTestMap, "bond_square", "space_port", 4, 6},
		{"jungle", jungleTestMap, "jungle", "desert", 10, 8},
		{"beginning", beginningTestMap, "beginning", "terminus", 20, 11},
		{"two to four", twoToFourTestMap, "two", "four", 4, 6},
		{"beethoven", beethovenTestMap, "beethoven", "part", 9, 6},
		{"small to large", smallToLargeTestMap, "small", "large", 9, 8},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			graph := mustParseNetwork(t, test.network)
			paths := findBestPaths(graph, test.start, test.end, test.trains)
			output := simulateOutput(t, paths, test.trains, test.start, test.end)
			validateMovementOutput(t, graph, test.start, test.end, test.trains, output)

			if turns := outputTurns(output); turns > test.maxTurns {
				t.Fatalf("used %d turns, want at most %d\n%s", turns, test.maxTurns, output)
			}
		})
	}
}

func TestLondonRequiredTrainCounts(t *testing.T) {
	graph := mustParseNetwork(t, londonTestMap)
	for _, trains := range []int{1, 2, 3, 4, 100} {
		t.Run(strconv.Itoa(trains), func(t *testing.T) {
			paths := findBestPaths(graph, "waterloo", "st_pancras", trains)
			wantPaths := 2
			if trains == 1 {
				wantPaths = 1
			}
			if len(paths) != wantPaths {
				t.Fatalf("got %d routes, want %d: %v", len(paths), wantPaths, paths)
			}

			output := simulateOutput(t, paths, trains, "waterloo", "st_pancras")
			validateMovementOutput(t, graph, "waterloo", "st_pancras", trains, output)
		})
	}
}

func TestRequiredInputErrors(t *testing.T) {
	t.Run("argument count", func(t *testing.T) {
		for _, args := range [][]string{
			nil,
			{"map", "start", "end"},
			{"map", "start", "end", "1", "extra"},
		} {
			if _, err := parseArgs(args); err == nil {
				t.Fatalf("parseArgs(%q) accepted invalid argument count", args)
			}
		}
	})

	t.Run("train count", func(t *testing.T) {
		for _, count := range []string{"0", "-1", "one", "1.5"} {
			if _, err := parseArgs([]string{"map", "start", "end", count}); err == nil {
				t.Fatalf("accepted invalid train count %q", count)
			}
		}
	})

	t.Run("request stations", func(t *testing.T) {
		graph := mustParseNetwork(t, "stations:\na,0,0\nb,1,1\nconnections:\na-b")
		for _, input := range []*Input{
			{StartStation: "missing", EndStation: "b", NumTrains: 1},
			{StartStation: "a", EndStation: "missing", NumTrains: 1},
			{StartStation: "a", EndStation: "a", NumTrains: 1},
		} {
			if err := validateRequest(graph, input); err == nil {
				t.Fatalf("accepted invalid request %+v", input)
			}
		}
	})

	invalidMaps := map[string]string{
		"missing stations section":    "connections:\na-b",
		"missing connections section": "stations:\na,0,0",
		"duplicate coordinates":       "stations:\na,0,0\nb,0,0\nconnections:\na-b",
		"duplicate station":           "stations:\na,0,0\na,1,1\nconnections:",
		"invalid station name":        "stations:\nA,0,0\nconnections:",
		"negative x coordinate":       "stations:\na,-1,0\nconnections:",
		"negative y coordinate":       "stations:\na,0,-1\nconnections:",
		"non-integer coordinate":      "stations:\na,x,0\nconnections:",
		"unknown connection station":  "stations:\na,0,0\nconnections:\na-b",
		"duplicate connection":        "stations:\na,0,0\nb,1,1\nconnections:\na-b\na-b",
		"reversed connection":         "stations:\na,0,0\nb,1,1\nconnections:\na-b\nb-a",
	}
	for name, network := range invalidMaps {
		t.Run(name, func(t *testing.T) {
			if _, err := parseNetwork(strings.Split(network, "\n")); err == nil {
				t.Fatal("invalid map was accepted")
			}
		})
	}

	t.Run("too many stations", func(t *testing.T) {
		var network strings.Builder
		network.WriteString("stations:\n")
		for index := 0; index <= maxStations; index++ {
			fmt.Fprintf(&network, "s%d,%d,0\n", index, index)
		}
		network.WriteString("connections:\n")
		if _, err := parseNetwork(strings.Split(network.String(), "\n")); err == nil {
			t.Fatalf("accepted more than %d stations", maxStations)
		}
	})
}

func TestNoPath(t *testing.T) {
	graph := mustParseNetwork(t, `
stations:
start,0,0
end,1,0
isolated,2,0
connections:
start-isolated
`)
	if paths := findBestPaths(graph, "start", "end", 1); len(paths) != 0 {
		t.Fatalf("found paths in disconnected graph: %v", paths)
	}
}

func TestLargeCyclicMap(t *testing.T) {
	const stationCount = 1000
	var network strings.Builder
	network.WriteString("stations:\n")
	for index := 0; index < stationCount; index++ {
		fmt.Fprintf(&network, "s%d,%d,0\n", index, index)
	}
	network.WriteString("connections:\n")
	for index := 0; index < stationCount; index++ {
		fmt.Fprintf(&network, "s%d-s%d\n", index, (index+1)%stationCount)
	}

	graph := mustParseNetwork(t, network.String())
	paths := findBestPaths(graph, "s0", "s500", 20)
	output := simulateOutput(t, paths, 20, "s0", "s500")
	validateMovementOutput(t, graph, "s0", "s500", 20, output)
}

func TestCollidingFlowNodeNames(t *testing.T) {
	graph := mustParseNetwork(t, `
stations:
start,0,0
city,1,0
city_in,2,0
city_out,3,0
end,4,0
connections:
start-city
city-city_in
city_in-city_out
city_out-end
`)
	paths := findBestPaths(graph, "start", "end", 1)
	output := simulateOutput(t, paths, 1, "start", "end")
	validateMovementOutput(t, graph, "start", "end", 1, output)
}

func simulateOutput(
	t *testing.T,
	paths [][]string,
	trains int,
	start, end string,
) string {
	t.Helper()
	var output bytes.Buffer
	if err := simulateAndPrint(paths, trains, start, end, &output); err != nil {
		t.Fatalf("simulate: %v; paths: %v", err, paths)
	}
	return output.String()
}

func outputTurns(output string) int {
	output = strings.TrimSpace(output)
	if output == "" {
		return 0
	}
	return len(strings.Split(output, "\n"))
}

func validateMovementOutput(
	t *testing.T,
	graph *NetworkGraph,
	start, end string,
	numTrains int,
	output string,
) {
	t.Helper()
	positions := make([]string, numTrains+1)
	for trainID := 1; trainID <= numTrains; trainID++ {
		positions[trainID] = start
	}

	for turnIndex, line := range strings.Split(strings.TrimSpace(output), "\n") {
		if strings.TrimSpace(line) == "" {
			t.Fatalf("turn %d is blank", turnIndex+1)
		}
		moved := make(map[int]bool)
		usedTracks := make(map[track]bool)
		nextPositions := append([]string(nil), positions...)

		for _, token := range strings.Fields(line) {
			trainPart, station, found := strings.Cut(token, "-")
			if !found || !strings.HasPrefix(trainPart, "T") || station == "" {
				t.Fatalf("turn %d has invalid movement %q", turnIndex+1, token)
			}
			trainID, err := strconv.Atoi(strings.TrimPrefix(trainPart, "T"))
			if err != nil || trainID < 1 || trainID > numTrains {
				t.Fatalf("turn %d has invalid train in %q", turnIndex+1, token)
			}
			if moved[trainID] {
				t.Fatalf("train T%d moves more than once in turn %d", trainID, turnIndex+1)
			}
			if positions[trainID] == end {
				t.Fatalf("train T%d moves after reaching %s", trainID, end)
			}

			from := positions[trainID]
			fromStation, destination := graph.Stations[from], graph.Stations[station]
			if fromStation == nil || destination == nil || !fromStation.hasNeighbor(destination) {
				t.Fatalf("turn %d contains invalid move T%d: %s -> %s", turnIndex+1, trainID, from, station)
			}
			usedTrack := newTrack(from, station)
			if usedTracks[usedTrack] {
				t.Fatalf("track %s-%s is used twice in turn %d", usedTrack.first, usedTrack.second, turnIndex+1)
			}

			moved[trainID] = true
			usedTracks[usedTrack] = true
			nextPositions[trainID] = station
		}

		occupied := make(map[string]int)
		for trainID := 1; trainID <= numTrains; trainID++ {
			station := nextPositions[trainID]
			if station == start || station == end {
				continue
			}
			if other := occupied[station]; other != 0 {
				t.Fatalf("trains T%d and T%d occupy %s after turn %d", other, trainID, station, turnIndex+1)
			}
			occupied[station] = trainID
		}
		positions = nextPositions
	}

	for trainID := 1; trainID <= numTrains; trainID++ {
		if positions[trainID] != end {
			t.Errorf("train T%d finished at %s, want %s", trainID, positions[trainID], end)
		}
	}
}

const bondSquareTestMap = `
stations:
bond_square,20,6
apple_avenue,7,7
orange_junction,6,1
space_port,1,11
connections:
bond_square-apple_avenue
apple_avenue-orange_junction
orange_junction-space_port
`

const beginningTestMap = `
stations:
beginning,0,0
near,1,0
far,1,3
terminus,0,3
connections:
beginning-near
beginning-terminus
near-far
terminus-far
`

const twoToFourTestMap = `
stations:
one,1,1
two,2,2
three,3,3
four,4,4
five,5,5
six,6,6
connections:
two-three
five-one
three-one
two-five
one-four
six-two
one-six
`

const beethovenTestMap = `
stations:
beethoven,1,6
verdi,7,1
albinoni,1,1
handel,3,14
mozart,14,9
part,10,0
connections:
beethoven-handel
handel-mozart
beethoven-verdi
verdi-part
verdi-albinoni
beethoven-albinoni
albinoni-mozart
mozart-part
`

const smallToLargeTestMap = `
stations:
small,4,0
large,4,6
00,0,0
01,0,1
02,0,2
03,0,3
04,0,4
05,0,5
10,1,0
11,1,1
12,1,2
13,1,3
14,1,4
15,1,5
20,2,0
21,2,1
22,2,2
23,2,3
24,2,4
25,2,5
30,3,0
31,3,1
32,3,2
33,3,3
34,3,4
35,3,5
36,3,6
connections:
24-25
24-23
23-12
small-32
32-33
33-34
34-35
35-36
36-22
small-10
10-11
10-20
11-12
11-14
12-large
12-03
small-13
13-14
14-15
small-00
00-01
01-02
02-03
03-04
20-21
20-25
21-15
21-22
21-30
22-large
25-30
30-31
31-large
04-05
05-large
`
