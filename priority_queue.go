package main

type QueueItem struct {
	Node     string
	Distance int
}

type PriorityQueue []*QueueItem

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Distance < pq[j].Distance
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(value any) {
	*pq = append(*pq, value.(*QueueItem))
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	lastIndex := len(old) - 1
	item := old[lastIndex]

	old[lastIndex] = nil
	*pq = old[:lastIndex]

	return item
}