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
}

type turnState struct {
	moves      []trainMove
	occupied   map[string]bool
	usedTracks map[track]bool
	nextActive []activeTrain
}

func newSimulation(
	paths [][]string,
	numTrains int,
	startStation, endStation string,
	output io.Writer,
) (*simulation, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("no paths available for simulation")
	}
	for index, path := range paths {
		if len(path) < 2 || path[0] != startStation || path[len(path)-1] != endStation {
			return nil, fmt.Errorf("invalid path %d", index)
		}
	}

	return &simulation{
		paths:        paths,
		waiting:      assignTrainIDs(paths, numTrains),
		totalTrains:  numTrains,
		startStation: startStation,
		endStation:   endStation,
		output:       output,
	}, nil
}

func simulateAndPrint(
	paths [][]string,
	numTrains int,
	startStation, endStation string,
	output io.Writer,
) error {
	simulation, err := newSimulation(paths, numTrains, startStation, endStation, output)
	if err != nil {
		return err
	}
	return simulation.run()
}

func (s *simulation) run() error {
	for s.finished < s.totalTrains {
		moves, err := s.runTurn()
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(s.output, formatMoves(moves)); err != nil {
			return fmt.Errorf("write train movements: %w", err)
		}
	}
	return nil
}

func (s *simulation) runTurn() ([]trainMove, error) {
	state := &turnState{
		occupied:   make(map[string]bool),
		usedTracks: make(map[track]bool),
	}

	s.moveActiveTrains(state)
	s.launchWaitingTrains(state)
	s.active = state.nextActive

	if len(state.moves) == 0 {
		return nil, fmt.Errorf("train movement deadlock")
	}

	sort.Slice(state.moves, func(i, j int) bool {
		return state.moves[i].trainID < state.moves[j].trainID
	})
	return state.moves, nil
}

func (s *simulation) moveActiveTrains(state *turnState) {
	for _, train := range s.active {
		current := train.path[train.pathIndex]
		next := train.path[train.pathIndex+1]

		if !s.canMove(state, current, next) {
			state.occupied[current] = true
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
		state.nextActive = append(state.nextActive, train)
	}
}

func (s *simulation) launchWaitingTrains(state *turnState) {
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
