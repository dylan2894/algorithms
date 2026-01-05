package main

import "fmt"

func BubbleSort(arr []int) []int {
	for i := 0; i < len(arr)-1; i++ {
		for j := 0; j < len(arr)-1-i; j++ {
			if arr[j] > arr[j+1] {
				temp := arr[j]
				arr[j] = arr[j+1]
				arr[j+1] = temp
			}
		}
	}

	return arr
}

func main() {
	unsorted := []int{38, 27, 43, 3, 9, 82, 10}
	fmt.Println("Unsorted array:", unsorted)

	sorted := BubbleSort(unsorted)
	fmt.Println("Sorted array:", sorted)
}
