package main

import "fmt"

func reverse(a [3][3][3]int) [3][3][3]int {

	var b [3][3][3]int

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			for k := 0; k < 3; k++ {
				b[i][j][k] = a[2-i][2-j][2-k]
			}
		}
	}

	return b
}

func main() {

	a := [3][3][3]int{
		{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}},
		{{10, 11, 12}, {13, 14, 15}, {16, 17, 18}},
		{{19, 20, 21}, {22, 23, 24}, {25, 26, 27}},
	}

	result := reverse(a)

	fmt.Println("Reversed 3D Array:")

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			for k := 0; k < 3; k++ {
				fmt.Print(result[i][j][k], " ")
			}
			fmt.Println()
		}
		fmt.Println()
	}
}
