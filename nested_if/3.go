// 3. Write a Go program to find the greatest among three numbers.
package main

import "fmt"

func main() {
	a := 50
	b := 20
	c := 30

	if a > b {
		if a > c {
			fmt.Println(" a is greatest")
		} else {
			fmt.Println("c is greatest")
		}

	} else {
		if b > c {
			fmt.Println("b is greatest")
		} else {
			fmt.Println("c is greatest")
		}
	}
}
