package main

import "fmt"

func main() {
	arr := [3]int{10, 20, 30}

	var sum int

	for i := 0; i < 3; i++ {

		sum += arr[i]
	}
	fmt.Println("Sum of array elements:", sum)
}
