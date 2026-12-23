package main

import "fmt"

func main() {
	var num [5]int

	fmt.Print("Enter the elements of the array:")
	for i := 0; i < 5; i++ {

		fmt.Scan(&num[i])
	}

	fmt.Println("Array Numbers:", num)
}
