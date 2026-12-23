package main

import "fmt"

func main() {
	var arr [5]int

	fmt.Print("Enter the elements of array:")
	for i := 0; i < 5; i++ {
		fmt.Scan(&arr[i])
	}

	fmt.Println("Array Elemets:")
	for i := 0; i < 5; i++ {
		fmt.Println(arr[i])
	}
}
