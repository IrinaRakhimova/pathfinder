package main

import (
	"container/heap"
	"math"
)

func findShortestResidualPath(
	graph FlowGraph,
	source string,
	sink string,
	potential map[string]int,
) (
	map[string]string,
	map[string]int,
	bool,
) {
	distance := make(map[string]int)
	previousNode := make(map[string]string)
	previousEdge := make(map[string]int)

	for node := range graph {
		distance[node] = math.MaxInt
	}

	distance[source] = 0

	queue := &PriorityQueue{}
	heap.Init(queue)

	heap.Push(queue, &QueueItem{
		Node:     source,
		Distance: 0,
	})

	for queue.Len() > 0 {
		item := heap.Pop(queue).(*QueueItem)
		current := item.Node

		if item.Distance != distance[current] {
			continue
		}

		for edgeIndex, edge := range graph[current] {
			if edge.Capacity <= 0 {
				continue
			}

			reducedCost :=
				edge.Cost +
					potential[current] -
					potential[edge.To]

			newDistance := distance[current] + reducedCost

			if newDistance >= distance[edge.To] {
				continue
			}

			distance[edge.To] = newDistance
			previousNode[edge.To] = current
			previousEdge[edge.To] = edgeIndex

			heap.Push(queue, &QueueItem{
				Node:     edge.To,
				Distance: newDistance,
			})
		}
	}

	if _, found := previousNode[sink]; !found {
		return nil, nil, false
	}

	for node, value := range distance {
		if value != math.MaxInt {
			potential[node] += value
		}
	}

	return previousNode, previousEdge, true
}