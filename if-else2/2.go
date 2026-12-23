// 2. Write a Go program to check whether a number is positive, negative, or zero.
package main

import "fmt"

func main() {
	i := 0

	if i > 0 {
		fmt.Println("The number is positive")
	} else if i < 0 {
		fmt.Println("The number is negative")
	} else {
		fmt.Println("The number is Zero")
	}
}
