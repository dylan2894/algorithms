package main

import "fmt"

func MergeSort(arr []int) []int {
	// 1. base case
	if len(arr) <= 1 {
		return arr
	}

	// 2. recursively MergeSort the 2 divided halves
	mid := len(arr) / 2
	left := MergeSort(arr[:mid])
	right := MergeSort(arr[mid:])

	// 3. combine the 2 halves
	return merge(left, right)
}

// merge combines two sorted arrays into a single sorted array.
func merge(left []int, right []int) []int {
	result := make([]int, 0, len(left)+len(right))
	k, j := 0, 0

	for k < len(left) && j < len(right) {
		if left[k] < right[j] {
			result = append(result, left[k])
			k++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	result = append(result, left[k:]...)
	result = append(result, right[j:]...)
	return result
}

func main() {
	unsorted := []int{38, 27, 43, 3, 9, 82, 10}
	fmt.Println("Unsorted array:", unsorted)

	sorted := MergeSort(unsorted)
	fmt.Println("Sorted array:", sorted)
}
