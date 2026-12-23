package main

import "fmt"

func main() {
	arr := [3]int{10, 20, 30}

	fmt.Println("Reverse of array:")
	for i := len(arr) - 1; i >= 0; i-- {

		fmt.Println(arr[i])

	}
}
