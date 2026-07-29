package main

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

type activeTrain struct {
	id        int
	path      []string
	pathIndex int
}

type trainMove struct {
	trainID int
	station string
}

type track struct {
	first  string
	second string
}

type simulation struct {
	paths        [][]string
	waiting      [][]int
	active       []activeTrain
	finished     int
	totalTrains  int
	startStation string
	endStation   string
	output       io.Writer
	graph        *NetworkGraph
	visualize    bool
	turnCount    int
	allTurnMoves [][]trainMove
}

type turnState struct {
	moves      []trainMove
	occupied   map[string]bool
	usedTracks map[track]bool
	nextActive []activeTrain
}

func simulateAndPrint(
	paths [][]string,
	numTrains int,
	startStation, endStation string,
	graph *NetworkGraph,
	visualize bool,
	output io.Writer,
) error {
	if len(paths) == 0 {
		return fmt.Errorf("no paths available for simulation")
	}
	for index, path := range paths {
		if len(path) < 2 || path[0] != startStation || path[len(path)-1] != endStation {
			return fmt.Errorf("invalid path %d", index)
		}
	}

	sim := &simulation{
		paths:        paths,
		waiting:      assignTrainIDs(paths, numTrains),
		totalTrains:  numTrains,
		startStation: startStation,
		endStation:   endStation,
		output:       output,
		graph:        graph,
		visualize:    visualize,
	}
	return sim.run()
}

func (s *simulation) run() error {
	var viz *StationGridVisualizer
	if s.visualize {
		viz = NewVisualizer(s.graph, s.totalTrains)
	}

	for s.finished < s.totalTrains {
		s.turnCount++
		moves, occupiedMap, err := s.runTurn()
		if err != nil {
			return err
		}

		// Store structured move data for colored summary rendering
		s.allTurnMoves = append(s.allTurnMoves, moves)

		if s.visualize && viz != nil {
			viz.RenderFrame(s.turnCount, occupiedMap, moves)
		} else {
			if _, err := fmt.Fprintln(s.output, formatMoves(moves)); err != nil {
				return fmt.Errorf("write train movements: %w", err)
			}
		}
	}

	// Render the final summary screen in full color
	if s.visualize && viz != nil {
		viz.RenderSummary(s.allTurnMoves)
	}

	return nil
}

func (s *simulation) runTurn() ([]trainMove, map[string]int, error) {
	state := &turnState{
		occupied:   make(map[string]bool),
		usedTracks: make(map[track]bool),
	}
	occupiedTrains := make(map[string]int)

	s.moveActiveTrains(state, occupiedTrains)
	s.launchWaitingTrains(state, occupiedTrains)
	s.active = state.nextActive

	if len(state.moves) == 0 {
		return nil, nil, fmt.Errorf("train movement deadlock")
	}

	sort.Slice(state.moves, func(i, j int) bool {
		return state.moves[i].trainID < state.moves[j].trainID
	})
	return state.moves, occupiedTrains, nil
}

func (s *simulation) moveActiveTrains(state *turnState, occupiedTrains map[string]int) {
	for _, train := range s.active {
		current := train.path[train.pathIndex]
		next := train.path[train.pathIndex+1]

		if !s.canMove(state, current, next) {
			state.occupied[current] = true
			occupiedTrains[current] = train.id
			state.nextActive = append(state.nextActive, train)
			continue
		}

		train.pathIndex++
		state.usedTracks[newTrack(current, next)] = true
		state.moves = append(state.moves, trainMove{trainID: train.id, station: next})

		if next == s.endStation {
			s.finished++
			continue
		}

		state.occupied[next] = true
		occupiedTrains[next] = train.id
		state.nextActive = append(state.nextActive, train)
	}
}

func (s *simulation) launchWaitingTrains(state *turnState, occupiedTrains map[string]int) {
	for pathIndex, path := range s.paths {
		if len(s.waiting[pathIndex]) == 0 {
			continue
		}

		next := path[1]
		if !s.canMove(state, s.startStation, next) {
			continue
		}

		trainID := s.waiting[pathIndex][0]
		s.waiting[pathIndex] = s.waiting[pathIndex][1:]
		state.usedTracks[newTrack(s.startStation, next)] = true
		state.moves = append(state.moves, trainMove{trainID: trainID, station: next})

		if next == s.endStation {
			s.finished++
			continue
		}

		state.occupied[next] = true
		occupiedTrains[next] = trainID
		state.nextActive = append(state.nextActive, activeTrain{
			id:        trainID,
			path:      path,
			pathIndex: 1,
		})
	}
}

func (s *simulation) canMove(state *turnState, from, to string) bool {
	return !state.usedTracks[newTrack(from, to)] &&
		(to == s.endStation || !state.occupied[to])
}

func newTrack(first, second string) track {
	if first > second {
		first, second = second, first
	}
	return track{first: first, second: second}
}

func formatMoves(moves []trainMove) string {
	formatted := make([]string, len(moves))
	for index, move := range moves {
		formatted[index] = fmt.Sprintf("T%d-%s", move.trainID, move.station)
	}
	return strings.Join(formatted, " ")
}