package main

import (
	"fmt"
	"strings"
	"time"
)

// Terminal ANSI 256-color palette IDs for trains
var trainColors = []int{
	196, 208, 226, 46, 51, 21, 129, 201, 118, 214, 39, 207,
}

// GetANSIColor returns an ANSI escape code for a train's color
func GetANSIColor(trainID int) string {
	colorID := trainColors[(trainID-1)%len(trainColors)]
	return fmt.Sprintf("\033[38;5;%dm", colorID)
}

const (
	ResetColor = "\033[0m"
	BoldText   = "\033[1m"
	DimText    = "\033[2m"
)

// StationGridVisualizer renders an ASCII board with train color highlights
type StationGridVisualizer struct {
	graph     *NetworkGraph
	numTrains int
}

func NewVisualizer(graph *NetworkGraph, numTrains int) *StationGridVisualizer {
	return &StationGridVisualizer{
		graph:     graph,
		numTrains: numTrains,
	}
}

// RenderFrame draws the station map and highlights current train locations with a countdown
func (v *StationGridVisualizer) RenderFrame(turn int, occupied map[string]int, moves []trainMove) {
	// Clear terminal screen completely (\033[2J) and position cursor at top-left (\033[1;1H)
	fmt.Print("\033[2J\033[1;1H")

	fmt.Printf("%s=== TURN %d SIMULATION BOARD ===%s\n\n", BoldText, turn, ResetColor)

	// Display train color legend ONLY for selected trains
	fmt.Print("Train Colors: ")
	for tID := 1; tID <= v.numTrains; tID++ {
		color := GetANSIColor(tID)
		fmt.Printf("%s[T%d]%s ", color, tID, ResetColor)
	}
	fmt.Println("\n" + strings.Repeat("─", 60))

	// Render station status list
	for name, s := range v.graph.Stations {
		trainID, isOccupied := occupied[name]
		if isOccupied {
			color := GetANSIColor(trainID)
			fmt.Printf("  Station %s%-15s%s (X:%2d, Y:%2d) ──► Occupied by %s[T%d]%s\n",
				BoldText+color, name, ResetColor, s.X, s.Y, color, trainID, ResetColor)
		} else {
			fmt.Printf("  Station %s%-15s%s (X:%2d, Y:%2d) ──► %s[Empty]%s\n",
				DimText, name, ResetColor, s.X, s.Y, DimText, ResetColor)
		}
	}

	fmt.Println(strings.Repeat("─", 60))
	fmt.Print("Turn Moves: ")
	for _, m := range moves {
		color := GetANSIColor(m.trainID)
		fmt.Printf("%sT%d-%s%s ", color, m.trainID, m.station, ResetColor)
	}
	fmt.Println("\n" + strings.Repeat("─", 60))

	// Live 5-second countdown ticker on the bottom line
	for secondsLeft := 5; secondsLeft > 0; secondsLeft-- {
		fmt.Printf("\r\033[K%sNext turn in %d second(s)...%s", BoldText, secondsLeft, ResetColor)
		time.Sleep(1 * time.Second)
	}
}

// RenderSummary displays a turn-by-turn overview of all movements in FULL COLOR
func (v *StationGridVisualizer) RenderSummary(allTurns [][]trainMove) {
	fmt.Print("\033[2J\033[1;1H") // Clear screen

	fmt.Printf("%s=== ITINERARY COMPLETE ===%s\n\n", BoldText, ResetColor)
	fmt.Printf("Total Trains: %d | Total Turns Required: %d\n\n", v.numTrains, len(allTurns))
	fmt.Println(BoldText + "Summary of All Turn Movements:" + ResetColor)
	fmt.Println(strings.Repeat("─", 60))

	for i, moves := range allTurns {
		var coloredMoves []string
		for _, m := range moves {
			color := GetANSIColor(m.trainID)
			coloredMoves = append(coloredMoves, fmt.Sprintf("%sT%d-%s%s", color, m.trainID, m.station, ResetColor))
		}
		fmt.Printf("  %sTurn %2d:%s %s\n", BoldText, i+1, ResetColor, strings.Join(coloredMoves, " "))
	}

	fmt.Println(strings.Repeat("─", 60))
	fmt.Println(BoldText + "Simulation finished successfully!" + ResetColor)
}