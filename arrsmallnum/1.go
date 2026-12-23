package main

import "fmt"

func main() {
	arr := [3]int{30, 10, 20}

	min := arr[0]
	for i := 1; i < 3; i++ {
		if arr[i] < min {
			min = arr[i]
		}
	}
	fmt.Println("Smallest number of array:", min)
}
