// 1. Write a Go program to check whether a number is even or odd.
package main

import "fmt"

func main() {
	i := 23

	if i%2 == 0 {
		fmt.Println("The number is even")
	} else {
		fmt.Println("The number is odd")
	}
}
