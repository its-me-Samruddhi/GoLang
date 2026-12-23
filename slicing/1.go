package main

import "fmt"

func main() {

	Slice_4 := []int{10, 20, 30, 40, 50}

	result1 := Slice_4[1:4]
	result2 := Slice_4[0:4]
	result3 := Slice_4[2:]
	result4 := Slice_4[:]
	result5 := Slice_4[:2]

	fmt.Println(result1, "", result2, "", result3, "", result4, "", result5)
}
