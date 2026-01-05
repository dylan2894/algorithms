package main

import "fmt"

type Graph struct {
	Adj map[int][]int
}

func DepthFirstSearch(graph Graph, currentNode int, visited map[int]bool) {
	visited[currentNode] = true
	fmt.Printf("Visited Node: %d\n", currentNode)

	for _, neighbour := range graph.Adj[currentNode] {
		if !visited[neighbour] {
			DepthFirstSearch(graph, neighbour, visited)
		}
	}
}

func main() {
	graph := Graph{
		Adj: map[int][]int{
			0: {1, 2},
			1: {0, 3, 4},
			2: {0, 4},
			3: {1},
			4: {1, 2},
		},
	}

	visited := make(map[int]bool)
	startNode := 0

	DepthFirstSearch(graph, startNode, visited)
	fmt.Println()
}
