package main

import "fmt"

func BreadthFirstSearch(graph map[int][]int, currentNode int, visited map[int]bool) {
	visited[currentNode] = true
	fmt.Printf("Visited Node: %d\n", currentNode)

}

func main() {
	graph := map[int][]int{
		0: {1, 2},
		1: {0, 3, 4},
		2: {0, 4},
		3: {1},
		4: {1, 2},
	}
	visited := map[int]bool{}
	startNode := 0

	BreadthFirstSearch(graph, startNode, visited)
}
