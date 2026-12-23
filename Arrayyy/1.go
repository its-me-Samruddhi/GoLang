package main

import "fmt"

func main() {
	marks := [5]int{30, 40, 10, 60, 70}

	for i := 0; i < 5; i++ {
		fmt.Println(marks[i])
	}

	marks[2] = 80

	fmt.Println("Updated Array")

	for i := 0; i < 5; i++ {

		fmt.Println(marks[i])
	}

}
