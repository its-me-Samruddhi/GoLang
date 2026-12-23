// Create an array of 5 integers and use a range loop to print all its elements along with their indexes.
package main

import "fmt"

func main() {
	arr := [5]int{10, 20, 30, 40, 50}

	for index, value := range arr {
		fmt.Println(index, value)
	}
}
