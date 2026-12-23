package main

import "fmt"

func main() {

	Slice_3 := []int{2, 4, 6, 7, 8, 9}

	for i := 0; i < len(Slice_3); i++ {
		if Slice_3[i]%2 == 0 {

			fmt.Println("Even Number from Slice:", Slice_3[i])

		} else {
			fmt.Println("Odd Numbers from Slice:", Slice_3[i])
		}
	}
}
