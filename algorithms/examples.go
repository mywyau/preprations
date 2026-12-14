package main

import "fmt"

func lowerBound(values []int, target int) int {
	left, right := 0, len(values)
	for left < right {
		middle := left + (right-left)/2
		if values[middle] < target {
			left = middle + 1
		} else {
			right = middle
		}
	}
	return left
}

// Prefix sums, their differences from target, and the result must fit in int64.
func countSubarrays(values []int64, target int64) int64 {
	seen := map[int64]int64{0: 1}
	var prefix, count int64
	for _, value := range values {
		prefix += value
		count += seen[prefix-target]
		seen[prefix]++
	}
	return count
}

// Nodes are numbered 0 through len(graph)-1. Unreachable nodes have distance -1.
func hopDistances(graph [][]int, start int) []int {
	if start < 0 || start >= len(graph) {
		return nil
	}
	distances := make([]int, len(graph))
	for i := range distances {
		distances[i] = -1
	}
	distances[start] = 0
	queue := []int{start}
	for head := 0; head < len(queue); head++ {
		node := queue[head]
		for _, neighbour := range graph[node] {
			if distances[neighbour] == -1 {
				distances[neighbour] = distances[node] + 1
				queue = append(queue, neighbour)
			}
		}
	}
	return distances
}

func main() {
	fmt.Println("lower bound:", lowerBound([]int{1, 3, 3, 7}, 3))
	fmt.Println("subarrays:", countSubarrays([]int64{2, -1, 2, 1}, 3))
	graph := [][]int{{1, 2}, {3}, {3}, nil, nil}
	fmt.Println("hop distances:", hopDistances(graph, 0))
}
