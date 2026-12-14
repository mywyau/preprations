package main

import (
	"container/heap"
	"fmt"
	"slices"
)

type minHeap []int

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *minHeap) Push(value any) {
	*h = append(*h, value.(int))
}

func (h *minHeap) Pop() any {
	last := len(*h) - 1
	value := (*h)[last]
	*h = (*h)[:last]
	return value
}

// topK returns up to k values in increasing order without changing values.
func topK(values []int, k int) []int {
	if k <= 0 || len(values) == 0 {
		return nil
	}
	k = min(k, len(values))
	retained := minHeap(slices.Clone(values[:k]))
	heap.Init(&retained)
	for _, value := range values[k:] {
		if value > retained[0] {
			retained[0] = value
			heap.Fix(&retained, 0)
		}
	}
	slices.Sort(retained)
	return retained
}

// Vertices are numbered from zero through len(parent)-1.
type unionFind struct {
	parent []int
	size   []int
}

func newUnionFind(vertices int) *unionFind {
	sets := &unionFind{parent: make([]int, vertices), size: make([]int, vertices)}
	for vertex := range sets.parent {
		sets.parent[vertex] = vertex
		sets.size[vertex] = 1
	}
	return sets
}

func (sets *unionFind) find(vertex int) int {
	for vertex != sets.parent[vertex] {
		sets.parent[vertex] = sets.parent[sets.parent[vertex]]
		vertex = sets.parent[vertex]
	}
	return vertex
}

// join reports whether the endpoints had been in distinct components.
func (sets *unionFind) join(a, b int) bool {
	rootA, rootB := sets.find(a), sets.find(b)
	if rootA == rootB {
		return false
	}
	if sets.size[rootA] < sets.size[rootB] {
		rootA, rootB = rootB, rootA
	}
	sets.parent[rootB] = rootA
	sets.size[rootA] += sets.size[rootB]
	return true
}

func main() {
	fmt.Println("three largest:", topK([]int{7, 1, 9, 7, 2, 8}, 3))
	sets := newUnionFind(4)
	sets.join(0, 1)
	sets.join(1, 2)
	fmt.Println("0 and 2 connected:", sets.find(0) == sets.find(2))
	fmt.Println("0 and 3 connected:", sets.find(0) == sets.find(3))
}
