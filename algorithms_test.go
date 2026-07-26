package main

import "testing"

func TestFindAllPathsChoosesBestPathSet(t *testing.T) {
	graph := &NetworkGraph{Stations: make(map[string]*Station)}

	connections := [][2]string{
		{"jungle", "grasslands"},
		{"mountain", "treetop"},
		{"clouds", "wetlands"},
		{"downtown", "metropolis"},
		{"green_belt", "village"},
		{"suburbs", "clouds"},
		{"industrial", "desert"},
		{"jungle", "farms"},
		{"village", "mountain"},
		{"wetlands", "desert"},
		{"grasslands", "suburbs"},
		{"jungle", "green_belt"},
		{"farms", "downtown"},
		{"treetop", "desert"},
		{"metropolis", "industrial"},
		{"mountain", "wetlands"},
		{"farms", "mountain"},
	}

	for _, connection := range connections {
		for _, name := range connection {
			if graph.Stations[name] == nil {
				graph.Stations[name] = &Station{Name: name}
			}
		}

		a := graph.Stations[connection[0]]
		b := graph.Stations[connection[1]]
		a.Neighbors = append(a.Neighbors, b)
		b.Neighbors = append(b.Neighbors, a)
	}

	paths := FindAllPaths(graph, "jungle", "desert", 10)

	if len(paths) != 3 {
		t.Fatalf("FindAllPaths returned %d paths, want 3: %v", len(paths), paths)
	}

	if turns := calculateTurns(paths, 10); turns != 8 {
		t.Fatalf("calculateTurns returned %d, want 8; paths: %v", turns, paths)
	}
}
