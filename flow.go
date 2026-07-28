package main

type flowNetwork struct {
	capacity map[string]map[string]int
	flow     map[string]map[string]int
	adjacent map[string][]string
	station  map[string]string
}

func newFlowNetwork() *flowNetwork {
	return &flowNetwork{
		capacity: make(map[string]map[string]int),
		flow:     make(map[string]map[string]int),
		adjacent: make(map[string][]string),
		station:  make(map[string]string),
	}
}

func (f *flowNetwork) addEdge(from, to string, capacity int) {
	f.ensureNode(from)
	f.ensureNode(to)
	f.capacity[from][to] = capacity

	if !containsString(f.adjacent[from], to) {
		f.adjacent[from] = append(f.adjacent[from], to)
	}
	if !containsString(f.adjacent[to], from) {
		f.adjacent[to] = append(f.adjacent[to], from)
	}
}

func (f *flowNetwork) ensureNode(node string) {
	if f.capacity[node] != nil {
		return
	}
	f.capacity[node] = make(map[string]int)
	f.flow[node] = make(map[string]int)
}

func (f *flowNetwork) residualCapacity(from, to string) int {
	return f.capacity[from][to] - f.flow[from][to]
}

func (f *flowNetwork) augment(from, to string) {
	f.flow[from][to]++
	f.flow[to][from]--
}

func (f *flowNetwork) registerStation(name string) {
	f.station[name] = name
	f.station[inNode(name)] = name
	f.station[outNode(name)] = name
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
