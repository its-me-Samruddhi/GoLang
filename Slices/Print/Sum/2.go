//Find the sum of all elements

package main

import "fmt"

func main() {

	Slice_2 := []int{10, 20, 30, 40, 50}
	var sum int

	for i := 0; i < len(Slice_2); i++ {
		sum += Slice_2[i]
	}

	fmt.Println("Sum of Slices:", sum)

}
