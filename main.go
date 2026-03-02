package main

import "fmt"

// insertion
func insert(arr []int, pos int, value int) []int {
	if pos < 0 || pos > len(arr) {
		return arr
	}
	arr = append(arr[:pos], append([]int{value}, arr[pos:]...)...)
	return arr
}

// modify
func modify(arr []int, pos int, value int) []int {
	if pos < 0 || pos >= len(arr) {
		return arr
	}
	arr[pos] = value
	return arr
}

// deletion
func deleteAt(arr []int, pos int) []int {
	if pos < 0 || pos >= len(arr) {
		return arr
	}
	arr = append(arr[:pos], arr[pos+1:]...)
	return arr
}

// search
func search(arr []int, value int) int {
	for i, v := range arr {
		if v == value {
			return i
		}
	}
	return -1
}

// find max
func findmax(arr []int) int {
	if len(arr) == 0 {
		return 0
	}
	max := arr[0]
	for i := 1; i < len(arr); i++ {
		if max < arr[i] {
			max = arr[i]
		}
	}
	return max
}

// find min
func findmin(arr []int) int {
	if len(arr) == 0 {
		return 0
	}
	min := arr[0]
	for i := 1; i < len(arr); i++ {
		if min > arr[i] {
			min = arr[i]
		}
	}
	return min
}

func main() {
	fmt.Println("Reusable Array Utilities")

	arr := []int{10, 20, 30, 40}

	arr = insert(arr, 2, 25)
	fmt.Println("After Insert:", arr)

	arr = modify(arr, 1, 15)
	fmt.Println("After Modify:", arr)

	arr = deleteAt(arr, 3)
	fmt.Println("After Delete:", arr)

	fmt.Println("Search 25:", search(arr, 25))
	fmt.Println("Max:", findmax(arr))
	fmt.Println("Min:", findmin(arr))
}