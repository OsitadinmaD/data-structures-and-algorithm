package main

import "fmt"

func main() {
	a := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}

	fmt.Println(binarySearch(a, 300))
}

func binarySearch(arr []int, value int) (bool, int) {
	a := len(arr)

	if a == 1 {
		return false, value
	} else {
		if value > arr[a/2] {
			return binarySearch(arr[a/2:], value)
		} else if value < arr[a/2] {
			return binarySearch(arr[:a/2], value)
		} else {
			return true, arr[a/2]
		}
	}
}
