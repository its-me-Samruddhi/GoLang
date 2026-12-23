package main

import "fmt"

func main() {
	arr := [3]int{20, 30, 10}
	var max int

	max = arr[0]
	for i := 1; i < 3; i++ {
		if arr[i] > max {
			max = arr[i]
		}
	}

	fmt.Println("Largest number of array:", max)

}
