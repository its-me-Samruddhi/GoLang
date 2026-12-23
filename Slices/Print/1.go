//Create a slice and print all elements. .....Find the length of a slice....Find the sum of all elements....Count even and odd numbers.

package main

import "fmt"

func main() {

	Slice_1 := []int{10, 20, 30, 40, 50}

	fmt.Println(Slice_1)

	fmt.Println(len(Slice_1)) //Length of slice
	fmt.Println(cap(Slice_1)) //Capacity of slice

}
