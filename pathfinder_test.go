package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestLondonRoutes(t *testing.T) {
	graph := mustParseNetwork(t, londonTestMap)

	oneTrainPaths := findBestPaths(graph, "waterloo", "st_pancras", 1)
	if len(oneTrainPaths) != 1 {
		t.Fatalf("one train: got %d paths, want 1", len(oneTrainPaths))
	}

	fourTrainPaths := findBestPaths(graph, "waterloo", "st_pancras", 4)
	if len(fourTrainPaths) != 2 {
		t.Fatalf("four trains: got %d paths, want 2", len(fourTrainPaths))
	}
	if turns := completionTurns(fourTrainPaths, 4); turns != 3 {
		t.Fatalf("four trains: got %d turns, want 3", turns)
	}
}

func TestJungleRoutes(t *testing.T) {
	graph := mustParseNetwork(t, jungleTestMap)
	paths := findBestPaths(graph, "jungle", "desert", 10)

	if turns := completionTurns(paths, 10); turns > 8 {
		t.Fatalf("got %d turns, want at most 8; paths: %v", turns, paths)
	}

	var output bytes.Buffer
	// FIX: Pass 'graph' and 'false' as arguments 5 and 6
	if err := simulateAndPrint(paths, 10, "jungle", "desert", graph, false, &output); err != nil {
		t.Fatalf("simulate: %v", err)
	}
	if turns := len(strings.Split(strings.TrimSpace(output.String()), "\n")); turns != 8 {
		t.Fatalf("simulation used %d turns, want 8\n%s", turns, output.String())
	}
}

func TestParserValidation(t *testing.T) {
	_, err := parseNetwork([]string{
		"stations:",
		"a,0,0",
		"b,0,0",
		"connections:",
		"a-b",
	})
	if err == nil {
		t.Fatal("duplicate coordinates were accepted")
	}

	graph := mustParseNetwork(t, `
stations:
	a	,	0	,	0 # start
	b,1,1
connections:
	a	-	b # track
`)
	if !graph.Stations["a"].hasNeighbor(graph.Stations["b"]) {
		t.Fatal("connection with horizontal whitespace and comments was not parsed")
	}
}

func TestStationNamesEndingInFlowSuffixes(t *testing.T) {
	graph := mustParseNetwork(t, `
stations:
start,0,0
middle_out,1,0
middle_in,2,0
end,3,0
connections:
start-middle_out
middle_out-middle_in
middle_in-end
`)

	paths := findBestPaths(graph, "start", "end", 1)
	if len(paths) != 1 {
		t.Fatalf("got %d paths, want 1", len(paths))
	}

	want := []string{"start", "middle_out", "middle_in", "end"}
	for index := range want {
		if paths[0][index] != want[index] {
			t.Fatalf("path = %v, want %v", paths[0], want)
		}
	}
}

func mustParseNetwork(t *testing.T, input string) *NetworkGraph {
	t.Helper()

	graph, err := parseNetwork(strings.Split(strings.TrimSpace(input), "\n"))
	if err != nil {
		t.Fatalf("parse network: %v", err)
	}
	return graph
}

const londonTestMap = `
stations:
waterloo,3,1
victoria,6,7
euston,11,23
st_pancras,5,15
connections:
waterloo-victoria
waterloo-euston
st_pancras-euston
victoria-st_pancras
`

const jungleTestMap = `
stations:
jungle,5,16
green_belt,6,1
village,5,7
mountain,9,16
treetop,0,4
grasslands,15,13
suburbs,4,9
clouds,0,0
wetlands,2,12
farms,11,10
downtown,4,4
metropolis,3,20
industrial,1,18
desert,9,0
connections:
jungle-grasslands
mountain-treetop
clouds-wetlands
downtown-metropolis
green_belt-village
suburbs-clouds
industrial-desert
jungle-farms
village-mountain
wetlands-desert
grasslands-suburbs
jungle-green_belt
farms-downtown
treetop-desert
metropolis-industrial
mountain-wetlands
farms-mountain
`
